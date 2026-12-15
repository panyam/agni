// Package pdfpages reads how many pages a PDF has, from the page tree's /Count, with no PDF library
// and no pdf2doc (agni issue 2577). `agnids datasheets create` reads it to create a datasheet before
// any page is read, and the server reads it to check a PDF someone uploads. It finds the document
// catalog through the last /Root reference, follows its /Pages reference, and reads that object's
// /Count. Objects packed in a compressed object stream (PDF 1.5) are unpacked first.
package pdfpages

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
)

var (
	objStart = regexp.MustCompile(`(\d+)\s+\d+\s+obj\b`)
	rootRef  = regexp.MustCompile(`/Root\s+(\d+)\s+\d+\s+R`)
	pagesRef = regexp.MustCompile(`/Pages\s+(\d+)\s+\d+\s+R`)
	count    = regexp.MustCompile(`/Count\s+(\d+)`)
	objStm   = regexp.MustCompile(`/Type\s*/ObjStm`)
	first    = regexp.MustCompile(`/First\s+(\d+)`)
	flate    = regexp.MustCompile(`/Filter\s*(\[\s*)?/FlateDecode`)
	stream   = regexp.MustCompile(`stream\r?\n`)
)

// maxUnpacked bounds what one object stream may inflate to, so a hostile PDF can't exhaust memory.
const maxUnpacked = 64 << 20

// Count answers how many pages the PDF in b has.
func Count(b []byte) (int, error) {
	if !bytes.HasPrefix(b, []byte("%PDF-")) {
		return 0, errors.New("not a PDF: it does not start with %PDF-")
	}
	objs := objects(b)
	roots := rootRef.FindAllSubmatch(b, -1)
	if len(roots) == 0 {
		return 0, errors.New("the PDF names no document catalog (/Root)")
	}
	root, ok := objs[atoi(roots[len(roots)-1][1])]
	if !ok {
		return 0, errors.New("the PDF's document catalog is not in the file")
	}
	m := pagesRef.FindSubmatch(root)
	if m == nil {
		return 0, errors.New("the PDF's document catalog names no page tree (/Pages)")
	}
	tree, ok := objs[atoi(m[1])]
	if !ok {
		return 0, errors.New("the PDF's page tree is not in the file")
	}
	c := count.FindSubmatch(tree)
	if c == nil {
		return 0, errors.New("the PDF's page tree has no /Count")
	}
	n := atoi(c[1])
	if n < 1 {
		return 0, fmt.Errorf("the PDF's page tree counts %d pages", n)
	}
	return n, nil
}

// objects maps each object number to its body, the later of two bodies winning as an incremental
// update's does, with the objects of each compressed object stream added.
func objects(b []byte) map[int][]byte {
	out := map[int][]byte{}
	starts := objStart.FindAllSubmatchIndex(b, -1)
	var packed [][]byte
	for i, s := range starts {
		end := len(b)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		body := b[s[1]:end]
		if j := bytes.Index(body, []byte("endobj")); j >= 0 {
			body = body[:j]
		}
		out[atoi(b[s[2]:s[3]])] = body
		if objStm.Match(dictOf(body)) {
			packed = append(packed, body)
		}
	}
	for _, body := range packed {
		unpack(body, out)
	}
	return out
}

// dictOf is the part of an object's body before its stream, if it has one.
func dictOf(body []byte) []byte {
	if loc := stream.FindIndex(body); loc != nil {
		return body[:loc[0]]
	}
	return body
}

// unpack adds the objects of the object stream body to out, leaving out any already there from the
// file itself. A stream it can't read adds nothing.
func unpack(body []byte, out map[int][]byte) {
	loc := stream.FindIndex(body)
	if loc == nil {
		return
	}
	dict, data := body[:loc[0]], body[loc[1]:]
	if j := bytes.LastIndex(data, []byte("endstream")); j >= 0 {
		data = data[:j]
	}
	if flate.Match(dict) {
		r, err := zlib.NewReader(bytes.NewReader(data))
		if err != nil {
			return
		}
		inflated, err := io.ReadAll(io.LimitReader(r, maxUnpacked))
		if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
			return
		}
		data = inflated
	}
	f := first.FindSubmatch(dict)
	if f == nil {
		return
	}
	off := atoi(f[1])
	if off > len(data) {
		return
	}
	nums := bytes.Fields(data[:off])
	for i := 0; i+1 < len(nums); i += 2 {
		start := off + atoi(nums[i+1])
		end := len(data)
		if i+3 < len(nums) {
			end = off + atoi(nums[i+3])
		}
		if start > end || end > len(data) {
			return
		}
		if n := atoi(nums[i]); out[n] == nil {
			out[n] = data[start:end]
		}
	}
}

func atoi(b []byte) int {
	n, err := strconv.Atoi(string(b))
	if err != nil {
		return -1
	}
	return n
}
