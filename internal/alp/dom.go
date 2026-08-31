// Package alp reads the American Legal Publishing (ALP) XML export of a code.
//
// The export is a set of XML documents, one per "split level" (usually a
// chapter). Each document holds a fragment of a single tree of LEVEL elements;
// ancestors that began in an earlier document are omitted, so documents must be
// processed in publication order. RECORD/@number is a code-wide sequence that
// defines that order.
package alp

import (
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// Elem is a generic XML element with its children in document order.
type Elem struct {
	Name  string
	Attr  map[string]string
	Nodes []Node
}

// Node is either an element or a run of character data.
type Node struct {
	Elem *Elem
	Text string
}

// Parse reads a whole XML document and returns its root element.
func Parse(r io.Reader) (*Elem, error) {
	dec := xml.NewDecoder(r)
	dec.Strict = true
	var stack []*Elem
	var root *Elem
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			e := &Elem{Name: t.Name.Local}
			if len(t.Attr) > 0 {
				e.Attr = make(map[string]string, len(t.Attr))
				for _, a := range t.Attr {
					e.Attr[a.Name.Local] = a.Value
				}
			}
			if n := len(stack); n > 0 {
				stack[n-1].Nodes = append(stack[n-1].Nodes, Node{Elem: e})
			} else if root == nil {
				root = e
			}
			stack = append(stack, e)
		case xml.EndElement:
			if n := len(stack); n > 0 {
				stack = stack[:n-1]
			}
		case xml.CharData:
			if n := len(stack); n > 0 && len(t) > 0 {
				stack[n-1].Nodes = append(stack[n-1].Nodes, Node{Text: string(t)})
			}
		}
	}
	if root == nil {
		return nil, fmt.Errorf("alp: no root element")
	}
	return root, nil
}

// A returns the value of an attribute, or "" when it is absent.
func (e *Elem) A(name string) string {
	if e == nil {
		return ""
	}
	return e.Attr[name]
}

// Children returns the direct child elements with the given name.
func (e *Elem) Children(name string) []*Elem {
	if e == nil {
		return nil
	}
	var out []*Elem
	for _, n := range e.Nodes {
		if n.Elem != nil && n.Elem.Name == name {
			out = append(out, n.Elem)
		}
	}
	return out
}

// Child returns the first direct child element with the given name, or nil.
func (e *Elem) Child(name string) *Elem {
	for _, c := range e.Children(name) {
		return c
	}
	return nil
}

// Descendants returns every element with the given name, at any depth.
func (e *Elem) Descendants(name string) []*Elem {
	var out []*Elem
	e.Walk(func(c *Elem) bool {
		if c.Name == name {
			out = append(out, c)
		}
		return true
	})
	return out
}

// Walk calls fn for every element in document order, including e itself.
// Returning false from fn skips that element's children.
func (e *Elem) Walk(fn func(*Elem) bool) {
	if e == nil || !fn(e) {
		return
	}
	for _, n := range e.Nodes {
		if n.Elem != nil {
			n.Elem.Walk(fn)
		}
	}
}

// alpNoise matches the publisher's page-marker annotations, e.g. "[ALP S-017]".
var alpNoise = regexp.MustCompile(`\[ALP [^\]]*\]`)

var whitespace = regexp.MustCompile(`\s+`)

// skipText lists elements whose text is publisher furniture, not law.
var skipText = map[string]bool{
	"HIGHLIGHTER": true,
	"TABLE":       true, // extracted separately, see Table
}

// Text flattens an element to a single line of plain text: publisher
// annotations are dropped, tables are excluded, and whitespace is collapsed.
func (e *Elem) Text() string {
	if e == nil {
		return ""
	}
	var b strings.Builder
	e.text(&b)
	return Normalize(b.String())
}

func (e *Elem) text(b *strings.Builder) {
	for _, n := range e.Nodes {
		if n.Elem == nil {
			b.WriteString(n.Text)
			continue
		}
		if skipText[n.Elem.Name] {
			continue
		}
		if n.Elem.Name == "LINEBRK" || n.Elem.Name == "TAB" {
			b.WriteString(" ")
		}
		n.Elem.text(b)
	}
}

// Normalize collapses whitespace and removes publisher annotations.
func Normalize(s string) string {
	s = alpNoise.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "\u00a0", " ")
	return strings.TrimSpace(whitespace.ReplaceAllString(s, " "))
}

// Rows returns a TABLE element as rows of plain-text cells.
func Rows(table *Elem) [][]string {
	var rows [][]string
	for _, r := range table.Children("ROW") {
		cols := r.Children("COL")
		row := make([]string, 0, len(cols))
		for _, c := range cols {
			row = append(row, c.Text())
		}
		rows = append(rows, row)
	}
	return rows
}
