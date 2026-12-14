package param

import (
	"slices"
	"strings"
	"unicode"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// corporateWords are the words a maker's legal name adds to its name, which MakerKey drops.
var corporateWords = map[string]bool{
	"INC": true, "INCORPORATED": true, "CORP": true, "CORPORATION": true, "CO": true, "COMPANY": true,
	"LTD": true, "LIMITED": true, "LLC": true, "GMBH": true, "AG": true, "SA": true, "PLC": true,
	"NV": true, "BV": true, "KK": true,
}

// MakerKey is how two spellings of a maker's name compare (agni issue 2503): upper-cased, with
// punctuation as spaces, and with the words of a legal name, such as Inc. or Corporation, dropped. So
// "Diodes Incorporated" and "Diodes Inc." have one key. A name the lexicon gives a maker another
// name for, such as TI, is mapped before it gets here.
func MakerKey(name string) string {
	words := strings.FieldsFunc(strings.ToUpper(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '&'
	})
	return strings.Join(slices.DeleteFunc(words, func(w string) bool { return corporateWords[w] }), " ")
}

// SameMaker reports whether two makers' names name one maker. They do when their keys are equal, or
// when one key's words begin the other's, since a datasheet often names a maker's division, such as
// Vishay Siliconix, where a schematic names Vishay. An empty name names no maker and matches none.
func SameMaker(a, b string) bool {
	ka, kb := strings.Fields(MakerKey(a)), strings.Fields(MakerKey(b))
	if len(ka) == 0 || len(kb) == 0 {
		return false
	}
	if len(ka) > len(kb) {
		ka, kb = kb, ka
	}
	return slices.Equal(ka, kb[:len(ka)])
}

// Candidates answers every datasheet entry a corpus holds for a part number, one per maker, in a
// stable order (agni issue 2503). A part that names its maker is judged against that maker's entry,
// and a part that names none against each.
type Candidates interface {
	Candidates(mpn string) []*parampb.PartSpec
}

// CandidatesOf answers p's entries for mpn. A provider that holds one entry per part number answers
// the one Lookup gives, or none.
func CandidatesOf(p ParamProvider, mpn string) []*parampb.PartSpec {
	if p == nil {
		return nil
	}
	if c, ok := p.(Candidates); ok {
		return c.Candidates(mpn)
	}
	if s := p.Lookup(mpn); s != nil {
		return []*parampb.PartSpec{s}
	}
	return nil
}

// ForMaker narrows a part's entries to the ones its maker made. name gives a maker the name the
// design's lexicon gives it, such as Texas Instruments for TI, and nil compares names as stated. With
// no maker named, every entry applies. A maker named with no entry of its own leaves none, so the part
// is judged against nothing rather than against another maker's figures.
func ForMaker(specs []*parampb.PartSpec, maker string, name func(string) string) []*parampb.PartSpec {
	if strings.TrimSpace(maker) == "" {
		return specs
	}
	if name == nil {
		name = strings.TrimSpace
	}
	var out []*parampb.PartSpec
	for _, s := range specs {
		if SameMaker(name(s.GetManufacturer()), name(maker)) {
			out = append(out, s)
		}
	}
	return out
}

// ClassFor is the device class a part's datasheet entries give it (agni issue 2503): the entries of
// the maker the part names, or every maker's when it names none, through name as ForMaker takes it.
// An entry stating no class has no say. When the entries that state one disagree, the part takes
// none, since a class from one maker's sheet would then stand for another's part.
func ClassFor(p ParamProvider, mpn, maker string, name func(string) string) string {
	return AgreedClass(ForMaker(CandidatesOf(p, mpn), maker, name))
}

// AgreedClass is the device class the entries that state one agree on, or "" when none states one
// or two disagree. Case and surrounding spaces do not count as a disagreement.
func AgreedClass(specs []*parampb.PartSpec) string {
	class := ""
	for _, s := range specs {
		c := strings.TrimSpace(s.GetDeviceClass())
		switch {
		case c == "":
		case class == "":
			class = c
		case !strings.EqualFold(c, class):
			return ""
		}
	}
	return class
}
