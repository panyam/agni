// Package sexpr is the shared s-expression parser for the format readers (KiCad, EDIF) and the
// coverage census. It is a tokenizer plus a generic AST. The KiCad and EDIF dialects differ at ONE
// point, how a quoted string's bytes are resolved, and StringMode selects that. Readers extract
// their format subset from the generic tree (readers/edif, readers/kicad), and the census walks it
// for the construct vocabulary.
//
// Parse reads the whole input into one string and builds the tree over it compactly, because an
// 80 MB board is about 8M atoms and a heap object per atom held it at 11 times its size (agni issue
// 945). Lists come from slabs and each list's Kids is sized exactly. Atoms are shared, so every atom
// with the same text and Quoted flag is ONE Node, which turns 7.9M atoms into 684K on that board.
// Their texts are copies rather than substrings of the input, so the input is garbage once Parse
// returns, and a reader that keeps a net name does not keep the whole file alive with it.
package sexpr

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
	"unsafe"
)

// Node is a parsed s-expression: an atom (IsList=false, text in Atom) or a list (IsList=true,
// elements in Kids). Quoted marks an atom that came from a "quoted" string, which the EDIF name
// grammar distinguishes from a bare symbol.
//
// A parsed atom is shared by every atom spelled the same way, so rewriting one means putting a new
// Node in its parent's Kids, never assigning its Atom, which would respell the word everywhere in the
// file. Lists are never shared. A parsed list's Kids has no spare capacity, so appending to it copies
// rather than writing over the next list's children. The two flags sit last so a Node is 48 bytes
// rather than 56.
type Node struct {
	Atom   string
	Kids   []*Node
	IsList bool
	Quoted bool
}

// Head returns the leading symbol of a list ("net" for (net ...)), or "" for an atom or a list
// whose first element is itself a list.
func (n *Node) Head() string {
	if n != nil && n.IsList && len(n.Kids) > 0 && !n.Kids[0].IsList {
		return n.Kids[0].Atom
	}
	return ""
}

// Arg returns the i-th element of a list (index 0 is the head), or nil if out of range.
func (n *Node) Arg(i int) *Node {
	if n != nil && n.IsList && i >= 0 && i < len(n.Kids) {
		return n.Kids[i]
	}
	return nil
}

// Child returns the first direct list child whose Head is name, or nil.
func (n *Node) Child(name string) *Node {
	if n == nil {
		return nil
	}
	for _, k := range n.Kids {
		if k.IsList && k.Head() == name {
			return k
		}
	}
	return nil
}

// Children returns all direct list children whose Head is name.
func (n *Node) Children(name string) []*Node {
	var out []*Node
	if n == nil {
		return out
	}
	for _, k := range n.Kids {
		if k.IsList && k.Head() == name {
			out = append(out, k)
		}
	}
	return out
}

// Text returns an atom's text, or "" for a list or nil.
func (n *Node) Text() string {
	if n != nil && !n.IsList {
		return n.Atom
	}
	return ""
}

// Collect appends every list in n's subtree (including n) whose Head is head.
func Collect(n *Node, head string, out *[]*Node) {
	if n == nil || !n.IsList {
		return
	}
	if n.Head() == head {
		*out = append(*out, n)
	}
	for _, k := range n.Kids {
		Collect(k, head, out)
	}
}

// StringMode selects how a quoted string's bytes are resolved, the only point where the KiCad and
// EDIF dialects diverge.
type StringMode int

const (
	// KiCadStrings decodes backslash escapes (\n -> newline, \t -> tab, \<c> -> <c>) and keeps
	// literal newlines. The backslash also escapes a quote, so \" does not terminate the string.
	KiCadStrings StringMode = iota
	// EDIFStrings decodes only %<decimal codes>% escapes and DROPS CR/LF inside a string, because
	// machine-generated EDIF is column-wrapped and dropping the newline rejoins a split token
	// (WS1-026). A backslash is an ordinary byte, and any '"' terminates the string.
	EDIFStrings
)

// Parse reads the top-level s-expression from r, resolving quoted strings per mode.
//
// The whole input must be that one expression. Leftover input is an error, because it means an
// unbalanced ')' closed the tree early and what was built is a truncated PREFIX that reads like a
// small clean board. A KiCad demo with 349 surplus parens read as 2 of its 71 footprints (agni issue
// 562).
func Parse(r io.Reader, mode StringMode) (*Node, error) {
	return ParseSkipping(r, mode)
}

// ParseSkipping is Parse leaving out every list whose head is one of skip, wherever it sits. A
// skipped list is still tokenized, so its strings cannot unbalance the parse, but it builds no node
// and its parent's Kids hold nothing for it. A reader names what it never reads, such as a KiCad
// board's zone fills, which are about a fifth of a large board's atoms (agni issue 946).
func ParseSkipping(r io.Reader, mode StringMode, skip ...string) (*Node, error) {
	return ParseWith(r, mode, Skips{Heads: skip})
}

// Skips says which lists a parse leaves out. A list in Heads is left out by its head alone. Some
// lists the head cannot decide, such as a KiCad footprint graphic on a layer no reader draws (agni
// issue 1005). A When rule leaves those out by the value of one of their children.
type Skips struct {
	Heads []string
	// HeadsFold matches a head to Heads ignoring ASCII case, as TakeFold does for Take, so a dialect
	// whose keywords ignore case leaves out every spelling of one (agni issue 2344).
	HeadsFold bool
	When      []SkipWhen
	// Implicit names lists in which a bare atom after the head opens a list of its own, which the
	// next ')' closes. KiCad's parser reads a keyword list this way, so a keyword written without
	// its '(' still reads (agni issue 681). Opened, when set, hears each such list as the parse
	// opens it, with the enclosing list's head and the keyword. A list that the parse leaves out is
	// read to its close by counting parentheses alone, so Implicit does not reach inside it.
	Implicit []string
	Opened   func(parent, keyword string)
	// Take names lists the parse hands to Took as each one closes, wherever it sits, and Took says
	// whether the list stays in its parent. A reader can then build what it wants from a list and
	// let the list go, so the tree never holds every list at once (agni issue 2338). TakeFold
	// matches a head to Take ignoring ASCII case, for a dialect whose keywords ignore case. A list
	// that the parse leaves out is never parsed, so Took hears nothing inside it, and the top-level
	// list is never handed over.
	Take     []string
	TakeFold bool
	Took     func(n *Node, path []Open) (keep bool)
}

// Open is a list the parse has opened and not yet closed, as Skips.Took sees each of a taken list's
// ancestors. List is the list's node, whose Kids the parse sets when the list closes. Kids holds the
// children read so far, head first. Kids is valid only during the call.
type Open struct {
	List *Node
	Kids []*Node
}

// Head returns the open list's leading symbol, or "" when it has none yet.
func (o Open) Head() string {
	if len(o.Kids) > 0 && !o.Kids[0].IsList {
		return o.Kids[0].Atom
	}
	return ""
}

// SkipWhen leaves out a list whose head is Head when Drop returns true for the value of its child
// list (Child value ...). Only a direct child counts, the first one found decides, and a list with
// no such child is kept. The parse reads ahead to the child without building nodes, so a list left
// out costs its tokens and nothing else, and a list kept is tokenized twice and built once.
type SkipWhen struct {
	Head, Child string
	Drop        func(value string) bool
}

// ParseWith is Parse leaving out every list that s names, wherever it sits. A skipped list is still
// tokenized, so its strings cannot unbalance the parse, but it builds no node and its parent's Kids
// hold nothing for it.
func ParseWith(r io.Reader, mode StringMode, s Skips) (*Node, error) {
	n, _, err := parseWith(r, mode, s)
	return n, err
}

// parseWith is ParseWith, also returning the tokenizer for a test to inspect.
func parseWith(r io.Reader, mode StringMode, s Skips) (*Node, *tokenizer, error) {
	t := &tokenizer{mode: mode, pin: -1}
	if l, ok := r.(Lender); ok {
		b := l.BorrowBytes()
		t.src = unsafe.String(unsafe.SliceData(b), len(b)) // #nosec G103 -- read-only view; the Lender contract forbids writes during the parse, and the tree keeps no substring
	} else {
		t.r = r
	}
	n, err := t.parse(s)
	if t.readErr != nil {
		return nil, t, t.readErr
	}
	return n, t, err
}

// parse reads the one top-level expression under s.
func (t *tokenizer) parse(s Skips) (*Node, error) {
	if len(s.Heads) > 0 {
		t.skip = make(map[string]bool, len(s.Heads))
		for _, h := range s.Heads {
			t.skip[h] = true
		}
		if s.HeadsFold {
			t.skipFold = map[string]bool{}
		}
	}
	if len(s.When) > 0 {
		t.when = make(map[string]SkipWhen, len(s.When))
		for _, w := range s.When {
			t.when[w.Head] = w
		}
	}
	if len(s.Implicit) > 0 {
		t.implicit = make(map[string]bool, len(s.Implicit))
		for _, h := range s.Implicit {
			t.implicit[h] = true
		}
		t.opened = s.Opened
	}
	if len(s.Take) > 0 && s.Took != nil {
		t.take = make(map[string]bool, len(s.Take))
		for _, h := range s.Take {
			t.take[h] = true
		}
		if s.TakeFold {
			t.takeFold = map[string]bool{}
		}
		t.took = s.Took
	}
	tok, err := t.scan()
	if err != nil {
		return nil, err
	}
	if tok.kind != tokLParen {
		return nil, fmt.Errorf("sexpr: expected '(' at start, got %q", tok.text)
	}
	n, err := t.parseList()
	if err != nil {
		return nil, err
	}
	switch tok, err := t.scan(); {
	case err != nil:
		return nil, err
	case tok.kind == tokEOF:
		return n, nil
	default:
		return nil, fmt.Errorf("sexpr: %q at line %d is outside the top-level expression, which an "+
			"unbalanced ')' closed early; the rest of the input is unread", tok.text, t.line())
	}
}

// A Lender is a reader that can lend the bytes it would read, so a parse tokenizes them in place
// rather than copying them. Jetson's board is 81 MB, and the copy doubled it while the board parsed
// (agni 2132). An in-memory file system's files lend, as fshost.MemFS's and goutils memfs's do.
//
// A lender promises that nobody writes to the bytes while a parse reads them. The parse keeps none
// of them, since every atom's text is a copy. A SkipWhen's Drop and a Skips.Opened callback are
// handed strings over the lent bytes, valid only during the call.
type Lender interface {
	BorrowBytes() []byte
}

// Borrow returns a reader over b that lends b to a parse, for a caller that already holds a file's
// bytes. The caller must not write to b until the parse returns.
func Borrow(b []byte) io.Reader { return lent{bytes.NewReader(b), b} }

type lent struct {
	*bytes.Reader
	b []byte
}

func (l lent) BorrowBytes() []byte { return l.b }

// chunkSize is how many bytes a parse reads from a reader that does not lend at a time (agni issue
// 2253). Reading the whole input first held an 81 MB copy of Jetson's board for the whole parse.
// Tests shrink it, so a refill lands inside every kind of token.
var chunkSize = 64 << 10

// fill reads more of the input into src, until the buffer is full or the input ends, and reports
// whether it got any. It keeps src from the token being scanned, or from a lookahead's start when
// one is running (see pin), and drops what lies before. A kept stretch longer than a chunk doubles
// the buffer, so a long list kept for a lookahead is copied a logarithmic number of times. A read
// error ends the input, and ParseWith returns the error.
//
// Two buffers take turns, so a parse reads into memory it has already touched. A fresh buffer per
// fill made each read fault in new pages, and the parse of Jetson's board ran 40% slower. So a
// token's text stays valid until the second fill after it is scanned, and a string kept across
// fills is cloned (see readToClose and implicitList).
func (t *tokenizer) fill() bool {
	if t.r == nil {
		return false
	}
	keep := t.mark
	if t.pin >= 0 && t.pin < keep {
		keep = t.pin
	}
	drop := min(max(keep-t.base, 0), t.pos)
	kept := t.src[drop:]
	t.lines += strings.Count(t.src[:drop], "\n")
	need := len(kept) + max(chunkSize, len(kept))
	buf := t.spare[:0]
	if cap(buf) < need {
		// At least two chunks, so a fill that keeps less than a chunk always fits the spare.
		buf = make([]byte, 0, max(need, 2*chunkSize))
	}
	buf = buf[:len(kept)]
	copy(buf, kept)
	t.spare = t.cur
	for len(buf) < cap(buf) && t.r != nil {
		n, err := t.r.Read(buf[len(buf):cap(buf)])
		buf = buf[:len(buf)+n]
		if err != nil {
			if err != io.EOF {
				t.readErr = err
			}
			t.r = nil
		}
	}
	t.base += drop
	t.pos -= drop
	t.cur = buf
	if len(buf) == 0 {
		t.src = ""
	} else {
		t.src = unsafe.String(unsafe.SliceData(buf), len(buf)) // #nosec G103 -- the next fill writes the other buffer, and only the one after writes this one again
	}
	t.maxSrc = max(t.maxSrc, len(t.src))
	return len(buf) > len(kept)
}

type tokKind int

const (
	tokLParen tokKind = iota
	tokRParen
	tokAtom
	tokString
	tokEOF
)

type token struct {
	kind tokKind
	text string
}

// Slab sizes, in elements. A slab starts small so a short file allocates little, and doubles to a
// cap so a large one does not hold a huge chunk alive for one retained node.
const (
	firstSlab   = 64
	maxNodeSlab = 1 << 14
	maxKidSlab  = 1 << 16
)

type tokenizer struct {
	src  string
	pos  int // offset of the next unread byte of src
	mode StringMode

	// A reader that does not lend is read a chunk at a time (see fill). src then holds a stretch of
	// the input, from input offset base.
	r       io.Reader // the input not yet read into src, or nil
	readErr error     // the error that ended the input early
	base    int       // input offset of src[0]
	lines   int       // newlines in the input before src
	mark    int       // input offset of the token being scanned, which fill keeps
	pin     int       // input offset a lookahead returns to, which fill keeps, or -1
	cur     []byte    // the buffer src views, or nil for a lent input, which is never written
	spare   []byte    // the buffer before cur, which the next fill writes
	maxSrc  int       // the longest src held, for a test

	stack []*Node // children gathered so far by every list still open, innermost last
	nodes []Node  // unused tail of the current node slab
	kids  []*Node // unused tail of the current Kids slab
	nSlab int     // size of the next node slab
	kSlab int     // size of the next Kids slab
	atomN []Node  // unused tail of the current atom slab, see atom
	aSlab int     // size of the next atom slab

	atoms  map[string]*Node // the shared bare atoms, by text
	quoted map[string]*Node // the shared quoted atoms, by text

	skip     map[string]bool     // heads of the lists ParseSkipping leaves out
	skipFold map[string]bool     // under HeadsFold, whether each head seen is left out
	when     map[string]SkipWhen // heads of the lists left out by a child's value, see SkipWhen

	implicit map[string]bool              // heads of the lists that open a list at a bare atom, see Skips
	opened   func(parent, keyword string) // hears each list opened at a bare atom

	take     map[string]bool                        // heads of the lists Took hears, see Skips
	takeFold map[string]bool                        // under TakeFold, whether each head seen is taken
	took     func(n *Node, path []Open) (keep bool) // hears each taken list as it closes, or nil
	open     []openList                             // the lists still open, outermost first, when took is set
	path     []Open                                 // the path handed to took, reused
}

// openList is a list still being read, and where its children start on the stack.
type openList struct {
	n    *Node
	base int
}

// line is the 1-based line of the next unread byte. Parse's own errors point there. It is counted
// only when an error needs it.
func (t *tokenizer) line() int {
	return 1 + t.lines + strings.Count(t.src[:t.pos], "\n")
}

// next reads one byte, reporting false at the end of the input.
func (t *tokenizer) next() (byte, bool) {
	if t.pos >= len(t.src) && !t.fill() {
		return 0, false
	}
	b := t.src[t.pos]
	t.pos++
	return b, true
}

func (t *tokenizer) scan() (token, error) {
	for {
		// next, written out: scan reads most bytes of the input, and a call here cost a third of a
		// board's parse. Between tokens a refill keeps nothing, so the mark moves up first.
		if t.pos >= len(t.src) {
			t.mark = t.base + t.pos
			if !t.fill() {
				return token{kind: tokEOF}, nil
			}
		}
		b := t.src[t.pos]
		t.pos++
		switch {
		case b == ' ' || b == '\t' || b == '\r' || b == '\n':
			continue
		case b == '(':
			return token{kind: tokLParen, text: "("}, nil
		case b == ')':
			return token{kind: tokRParen, text: ")"}, nil
		case b == '"':
			t.mark = t.base + t.pos - 1
			return t.scanString()
		default:
			t.mark = t.base + t.pos - 1
			if tok, whole := t.scanAtom(); whole {
				return tok, nil
			}
			return t.finishAtom(), nil
		}
	}
}

// scanString reads the body of a "..." string; the opening quote is already consumed. When the
// dialect rewrites none of the string's bytes, the string is a substring of the input. Otherwise
// decodeString decodes it, and the two dialects (see StringMode) differ there.
func (t *tokenizer) scanString() (token, error) {
	start := t.pos
	// Every string ends at a '"' in both dialects, so a string with none after it is unterminated
	// however its escapes resolve.
	var q int
	for from := start; ; {
		if i := strings.IndexByte(t.src[from:], '"'); i >= 0 {
			q = from + i - start
			break
		}
		from = len(t.src)
		base := t.base
		if !t.fill() {
			t.pos = len(t.src)
			return token{}, fmt.Errorf("sexpr: unterminated string")
		}
		start -= t.base - base
		from -= t.base - base
	}
	rest := t.src[start:]
	var special int
	if t.mode == KiCadStrings {
		special = strings.IndexByte(rest[:q], '\\')
	} else {
		special = strings.IndexAny(rest[:q], "%\r\n")
	}
	if special < 0 {
		t.pos = start + q + 1
		return token{kind: tokString, text: rest[:q]}, nil
	}
	t.pos = start + special
	return t.decodeString([]byte(rest[:special]))
}

// decodeString finishes a string. buf holds its bytes so far, and decoding starts at the first byte
// that needs rewriting.
func (t *tokenizer) decodeString(buf []byte) (token, error) {
	for {
		b, ok := t.next()
		if !ok {
			return token{}, fmt.Errorf("sexpr: unterminated string")
		}
		if t.mode == KiCadStrings && b == '\\' {
			n, ok := t.next()
			if !ok {
				return token{}, fmt.Errorf("sexpr: unterminated string")
			}
			switch n {
			case 'n':
				buf = append(buf, '\n')
			case 't':
				buf = append(buf, '\t')
			default:
				buf = append(buf, n)
			}
			continue
		}
		if b == '"' {
			return token{kind: tokString, text: string(buf)}, nil
		}
		if t.mode == EDIFStrings && b == '%' {
			// EDIF escapes characters as %<decimal code(s)>%, e.g. %10% -> newline,
			// %72 73% -> "HI". A '%' that does not form a valid escape is kept literally, with
			// its consumed bytes restored.
			raw, closed := t.readEDIFPercent()
			if dec, ok := decodeEDIFCodes(raw); ok && closed {
				buf = append(buf, dec...)
			} else {
				buf = append(buf, '%')
				buf = append(buf, raw...)
				if closed {
					buf = append(buf, '%')
				}
			}
			continue
		}
		if t.mode == EDIFStrings && (b == '\n' || b == '\r') {
			continue // rejoin a column-wrapped token
		}
		buf = append(buf, b)
	}
}

// readEDIFPercent reads the body of an EDIF %...% escape after the leading '%'. It returns the
// bytes between the percents and whether a closing '%' was found. CR/LF are dropped (a
// column-wrap may split the escape). A byte that cannot be part of a decimal code list ends the
// read and is left unread, so decodeString reprocesses it (it may be the closing quote); the
// caller then treats the sequence as a literal '%'.
func (t *tokenizer) readEDIFPercent() (raw []byte, closed bool) {
	for {
		b, ok := t.next()
		if !ok {
			return raw, false // end of input: decodeString's next read reports the unterminated string
		}
		switch {
		case b == '%':
			return raw, true
		case b == '\n' || b == '\r':
			// drop a column-wrap that split the escape
		case b >= '0' && b <= '9' || b == ' ' || b == '\t':
			raw = append(raw, b)
		default:
			t.pos--
			return raw, false
		}
	}
}

// decodeEDIFCodes turns the body of a %...% escape (whitespace-separated decimal character codes)
// into the runes it names. It reports false when the body is empty or any token is not a valid
// code, so the caller can keep the text literal.
func decodeEDIFCodes(raw []byte) ([]byte, bool) {
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return nil, false
	}
	var out []byte
	for _, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil || n < 0 || n > utf8.MaxRune {
			return nil, false
		}
		out = utf8.AppendRune(out, rune(n))
	}
	return out, true
}

// scanAtom reads a bare atom (symbol, number, &ref) whose first byte is already consumed, stopping
// at whitespace, a paren, or a quote, which is left unread. The atom is a substring of the input.
// whole is false when the atom ran to the end of src and may go on past it, and finishAtom then
// reads the rest. It reads src alone, so it stays small enough to inline into scan.
func (t *tokenizer) scanAtom() (tok token, whole bool) {
	start := t.pos - 1
	for t.pos < len(t.src) {
		switch t.src[t.pos] {
		case ' ', '\t', '\r', '\n', '(', ')', '"':
			return token{kind: tokAtom, text: t.src[start:t.pos]}, true
		}
		t.pos++
	}
	return token{}, false
}

// finishAtom reads an atom that scanAtom found running to the end of src, refilling as it goes.
// t.mark is its first byte, so every refill keeps it.
func (t *tokenizer) finishAtom() token {
	for {
		if t.pos >= len(t.src) && !t.fill() {
			return token{kind: tokAtom, text: t.src[t.mark-t.base:]}
		}
		switch t.src[t.pos] {
		case ' ', '\t', '\r', '\n', '(', ')', '"':
			return token{kind: tokAtom, text: t.src[t.mark-t.base : t.pos]}
		}
		t.pos++
	}
}

// parseList reads elements until the matching ')'. The opening '(' is already consumed. Children
// gather on t.stack and move into an exactly sized Kids once the list closes.
func (t *tokenizer) parseList() (*Node, error) {
	n := t.node()
	n.IsList = true
	base := len(t.stack)
	if t.took != nil {
		t.open = append(t.open, openList{n, base})
	}
	implicit := false // the head is in Skips.Implicit, so a bare atom after it opens a list
	for {
		tok, err := t.scan()
		if err != nil {
			return nil, err
		}
		switch tok.kind {
		case tokEOF:
			return nil, fmt.Errorf("sexpr: unexpected EOF inside list")
		case tokRParen:
			n.Kids = t.closeList(base)
			if t.took != nil {
				t.open[len(t.open)-1] = openList{}
				t.open = t.open[:len(t.open)-1]
			}
			return n, nil
		case tokLParen:
			skipped, err := t.skipped()
			if err != nil {
				return nil, err
			}
			if skipped {
				continue
			}
			child, err := t.parseList()
			if err != nil {
				return nil, err
			}
			if t.took != nil && !t.keep(child) {
				continue
			}
			t.stack = append(t.stack, child)
		case tokAtom, tokString:
			if len(t.stack) == base {
				implicit = t.implicit != nil && tok.kind == tokAtom && t.implicit[tok.text]
			} else if implicit && tok.kind == tokAtom {
				child, err := t.implicitList(t.stack[base].Atom, strings.Clone(tok.text)) // Opened hears it after the list is read
				if err != nil {
					return nil, err
				}
				if t.took == nil || t.keep(child) {
					t.stack = append(t.stack, child)
				}
				continue
			}
			t.stack = append(t.stack, t.atom(tok.text, tok.kind == tokString))
		}
	}
}

// implicitList reads a list that a bare keyword opened inside a parent named in Skips.Implicit. The
// keyword is its head, and the next ')' closes it, as KiCad reads (curved_edges no)filter_ratio 0.9).
func (t *tokenizer) implicitList(parent, keyword string) (*Node, error) {
	n := t.node()
	n.IsList = true
	base := len(t.stack)
	if t.took != nil {
		t.open = append(t.open, openList{n, base})
	}
	t.stack = append(t.stack, t.atom(keyword, false))
	for {
		tok, err := t.scan()
		if err != nil {
			return nil, err
		}
		switch tok.kind {
		case tokEOF:
			return nil, fmt.Errorf("sexpr: unexpected EOF inside list")
		case tokRParen:
			n.Kids = t.closeList(base)
			if t.took != nil {
				t.open[len(t.open)-1] = openList{}
				t.open = t.open[:len(t.open)-1]
			}
			if t.opened != nil {
				t.opened(parent, keyword)
			}
			return n, nil
		case tokLParen:
			child, err := t.parseList()
			if err != nil {
				return nil, err
			}
			if t.took == nil || t.keep(child) {
				t.stack = append(t.stack, child)
			}
		case tokAtom, tokString:
			t.stack = append(t.stack, t.atom(tok.text, tok.kind == tokString))
		}
	}
}

// skips reports whether Skips.Heads names head, ignoring case under HeadsFold.
func (t *tokenizer) skips(head string) bool {
	if t.skip[head] || t.skipFold == nil {
		return t.skip[head]
	}
	skip, seen := t.skipFold[head]
	if !seen {
		for k := range t.skip {
			if strings.EqualFold(k, head) {
				skip = true
				break
			}
		}
		t.skipFold[strings.Clone(head)] = skip // a token's text lasts only until the next refill
	}
	return skip
}

// keep hands a list that just closed to Skips.Took when Skips.Take names its head, and reports
// whether the list stays in its parent. A list Take does not name stays.
func (t *tokenizer) keep(n *Node) bool {
	h := n.Head()
	if h == "" {
		return true
	}
	taken := t.take[h]
	if t.takeFold != nil && !taken {
		var seen bool
		if taken, seen = t.takeFold[h]; !seen {
			for k := range t.take {
				if strings.EqualFold(k, h) {
					taken = true
					break
				}
			}
			t.takeFold[h] = taken // h is a parsed atom's text, a copy that outlives the input
		}
	}
	if !taken {
		return true
	}
	t.path = t.path[:0]
	for i, o := range t.open {
		end := len(t.stack)
		if i+1 < len(t.open) {
			end = t.open[i+1].base
		}
		t.path = append(t.path, Open{List: o.n, Kids: t.stack[o.base:end:end]})
	}
	if t.took(n, t.path) {
		return true
	}
	scrub(n)
	return false
}

// scrub clears every list in a subtree Took let go, so the subtree holds no pointer. Lists and their
// Kids come from slabs shared with the lists around them, and the collector keeps a whole slab while
// anything points into it. A slab kept by a list in the tree would keep every list its pointers
// reach, and so the whole parse (agni issue 2338). Atoms are shared, so scrub leaves them alone.
func scrub(n *Node) {
	for _, k := range n.Kids {
		if k.IsList {
			scrub(k)
		}
	}
	clear(n.Kids)
	n.Kids = nil
}

// skipped reads past the list just opened when the parse leaves it out, by its head or by a SkipWhen
// rule, and reports whether it did. Otherwise it leaves the position where it was, so the list parses
// as usual.
func (t *tokenizer) skipped() (bool, error) {
	if len(t.skip) == 0 && len(t.when) == 0 {
		return false, nil
	}
	// The lookahead may come back here, so a refill keeps the input from here on until it decides.
	// The pin comes off at every return, with no defer, since this runs for every list of a board.
	at := t.base + t.pos
	t.pin = at
	head, err := t.scan()
	if err != nil {
		t.pin = -1
		return false, err
	}
	if head.kind == tokAtom && t.skips(head.text) {
		t.pin = -1 // left out by its head alone, so nothing comes back, and a refill keeps none of it
		_, err := t.readToClose("")
		return err == nil, err
	}
	if w, ok := t.when[head.text]; ok && head.kind == tokAtom {
		value, err := t.readToClose(w.Child)
		if err != nil {
			t.pin = -1
			return false, err
		}
		if value != nil && w.Drop(*value) {
			t.pin = -1
			return true, nil
		}
	}
	t.pos = at - t.base
	t.pin = -1
	return false, nil
}

// readToClose reads to the end of the list whose head was just read, building nothing. With a child
// name it also returns the value of the first direct child list (child value ...), or nil when there
// is none.
func (t *tokenizer) readToClose(child string) (*string, error) {
	var value *string
	for depth := 1; depth > 0; {
		tok, err := t.scan()
		if err != nil {
			return nil, err
		}
		switch tok.kind {
		case tokEOF:
			return nil, fmt.Errorf("sexpr: unexpected EOF inside list")
		case tokLParen:
			depth++
			if depth != 2 || child == "" || value != nil {
				continue
			}
			name, err := t.scan()
			if err != nil {
				return nil, err
			}
			switch name.kind {
			case tokLParen:
				depth++
				continue
			case tokRParen:
				depth--
				continue
			}
			if name.kind != tokAtom || name.text != child {
				continue
			}
			v, err := t.scan()
			if err != nil {
				return nil, err
			}
			switch v.kind {
			case tokAtom, tokString:
				// Drop hears it once the list is read. A pinned refill outgrows the spare buffer, so
				// the bytes under it are not reused today, and the clone keeps a change to that safe.
				s := strings.Clone(v.text)
				value = &s
			case tokLParen:
				depth++
			case tokRParen:
				depth--
			}
		case tokRParen:
			depth--
		}
	}
	return value, nil
}

// node returns a zeroed Node from the current slab, starting a new slab when it runs out.
func (t *tokenizer) node() *Node {
	if len(t.nodes) == 0 {
		t.nSlab = nextSlab(t.nSlab, maxNodeSlab)
		t.nodes = make([]Node, t.nSlab)
	}
	n := &t.nodes[0]
	t.nodes = t.nodes[1:]
	return n
}

// closeList moves the children gathered above base off the stack into a Kids slice with no spare
// capacity, cut from the current Kids slab. A list too long for a slab gets its own slice. An empty
// list keeps a nil Kids.
func (t *tokenizer) closeList(base int) []*Node {
	k := len(t.stack) - base
	if k == 0 {
		return nil
	}
	var kids []*Node
	switch {
	case k <= len(t.kids):
	case k > maxKidSlab/4:
		kids = make([]*Node, k)
	default:
		t.kSlab = nextSlab(t.kSlab, maxKidSlab)
		t.kids = make([]*Node, max(t.kSlab, k))
	}
	if kids == nil {
		kids = t.kids[:k:k]
		t.kids = t.kids[k:]
	}
	copy(kids, t.stack[base:])
	t.stack = t.stack[:base]
	return kids
}

// nextSlab doubles a slab size from firstSlab up to limit.
func nextSlab(cur, limit int) int {
	if cur == 0 {
		return firstSlab
	}
	return min(cur*2, limit)
}

// atom returns the shared Node for an atom with text and quoted. The first time it sees the atom it
// makes the Node, with a copy of text. A board repeats its atoms heavily (684K distinct among 7.9M
// on an 80 MB one, mostly keywords and numbers), so sharing costs a map lookup per atom and saves a
// Node.
// atomTableCap bounds each atom table while Skips.Took drops lists.
const atomTableCap = 1 << 14

func (t *tokenizer) atom(text string, quoted bool) *Node {
	m := &t.atoms
	if quoted {
		m = &t.quoted
	}
	if n, ok := (*m)[text]; ok {
		return n
	}
	if *m == nil || t.took != nil && len(*m) >= atomTableCap {
		// While Skips.Took drops lists, most atoms belong to lists already gone, and the table would
		// keep every one until the parse ends. So the table starts again, and an atom a later list
		// repeats gets a node of its own (agni issue 2338).
		*m = make(map[string]*Node)
	}
	// Atoms come from slabs of their own. The atom map keeps every atom until the parse ends, and an
	// atom in a list's slab would keep the whole slab alive after Skips.Took let its lists go.
	if len(t.atomN) == 0 {
		t.aSlab = nextSlab(t.aSlab, maxNodeSlab)
		t.atomN = make([]Node, t.aSlab)
	}
	n := &t.atomN[0]
	t.atomN = t.atomN[1:]
	n.Atom = strings.Clone(text)
	n.Quoted = quoted
	(*m)[n.Atom] = n
	return n
}
