package alp

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"path"
	"sort"
	"strconv"
	"strings"
)

// Doc is one XML document from the export.
type Doc struct {
	// Name is the file name inside the archive, e.g. "0-0-0-128390.xml".
	Name string
	// FirstRecord is RECORD/@number of the first record in the document. The
	// numbers are a code-wide sequence, so sorting by them recovers
	// publication order across documents.
	FirstRecord int
	Root        *Elem
}

// Archive is an ALP XML export (a .zip as published by amlegal.com).
type Archive struct {
	zr    *zip.ReadCloser
	files []*zip.File // in publication order
}

// OpenArchive opens the export and determines the publication order of its
// documents. Order requires a cheap first pass that stops at the first RECORD
// of each document.
func OpenArchive(name string) (*Archive, error) {
	zr, err := zip.OpenReader(name)
	if err != nil {
		return nil, err
	}
	type entry struct {
		f     *zip.File
		first int
	}
	var entries []entry
	for _, f := range zr.File {
		if !strings.HasSuffix(f.Name, ".xml") || strings.Contains(f.Name, "/IMAGES/") {
			continue
		}
		n, err := firstRecordNumber(f)
		if err != nil {
			zr.Close()
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
		if n == 0 {
			continue // no records: not a content document
		}
		entries = append(entries, entry{f, n})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].first < entries[j].first })
	a := &Archive{zr: zr}
	for _, e := range entries {
		a.files = append(a.files, e.f)
	}
	return a, nil
}

func (a *Archive) Close() error { return a.zr.Close() }

// Len reports the number of content documents.
func (a *Archive) Len() int { return len(a.files) }

// Each parses every document in publication order and calls fn. Documents are
// parsed one at a time so that a 200MB export does not have to fit in memory.
func (a *Archive) Each(fn func(*Doc) error) error {
	for _, f := range a.files {
		doc, err := readDoc(f)
		if err != nil {
			return fmt.Errorf("%s: %w", f.Name, err)
		}
		if err := fn(doc); err != nil {
			return fmt.Errorf("%s: %w", f.Name, err)
		}
	}
	return nil
}

func readDoc(f *zip.File) (*Doc, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	root, err := Parse(rc)
	if err != nil {
		return nil, err
	}
	n, _ := strconv.Atoi(firstRecordOf(root))
	return &Doc{Name: path.Base(f.Name), FirstRecord: n, Root: root}, nil
}

func firstRecordOf(root *Elem) string {
	var num string
	root.Walk(func(e *Elem) bool {
		if num != "" {
			return false
		}
		if e.Name == "RECORD" {
			num = e.A("number")
			return false
		}
		return true
	})
	return num
}

// firstRecordNumber scans only far enough to read the first RECORD/@number.
func firstRecordNumber(f *zip.File) (int, error) {
	rc, err := f.Open()
	if err != nil {
		return 0, err
	}
	defer rc.Close()
	dec := xml.NewDecoder(rc)
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return 0, nil
		}
		if err != nil {
			return 0, err
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "RECORD" {
			continue
		}
		for _, a := range se.Attr {
			if a.Name.Local == "number" {
				return strconv.Atoi(a.Value)
			}
		}
		return 0, nil
	}
}
