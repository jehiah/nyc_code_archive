package law

import (
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/jehiah/nyc_code_archive/internal/alp"
)

// levelKinds maps the publisher's style names onto the structural level they
// represent. A style name that is absent (notably "Normal Level") is layout,
// not structure.
var levelKinds = map[string]string{
	"Title":             "title",
	"Chapter":           "chapter",
	"Subchapter":        "subchapter",
	"Subtitle":          "subtitle",
	"Part":              "part",
	"Subpart":           "subpart",
	"Article":           "article",
	"Subarticle":        "subarticle",
	"Subarticle - Part": "subarticle-part",
	"Appendix":          "appendix",
	"Section":           "section",
	"Subsection":        "subsection",
}

func isSectionKind(kind string) bool { return kind == "section" || kind == "subsection" }

type frame struct {
	depth int
	node  *Node
	slug  string
}

// Builder turns the documents of an ALP export into sections and an index. It
// keeps the ancestor stack across documents because the export only repeats an
// ancestor level in the document where that level begins.
type Builder struct {
	ds Dataset

	stack []frame
	root  []*Node

	// used records the file paths already emitted, so that two provisions that
	// slug to the same name do not overwrite each other.
	used map[string]bool

	currentThrough string
	sections       []*Section
	docs           int
}

func NewBuilder(ds Dataset) *Builder {
	return &Builder{ds: ds, used: map[string]bool{}}
}

func (b *Builder) Index() []*Node       { return b.root }
func (b *Builder) Sections() []*Section { return b.sections }
func (b *Builder) CurrentThrough() string {
	return b.currentThrough
}
func (b *Builder) Documents() int { return b.docs }

// AddDoc walks one document of the export. Documents must be added in
// publication order.
func (b *Builder) AddDoc(doc *alp.Doc) error {
	b.docs++
	for _, lvl := range doc.Root.Children("LEVEL") {
		b.walk(doc, lvl)
	}
	return nil
}

func (b *Builder) walk(doc *alp.Doc, e *alp.Elem) {
	kind := levelKinds[e.A("style-name")]
	depth, _ := strconv.Atoi(e.A("level-depth"))
	rec := e.Child("RECORD")
	heading := rec.Child("HEADING").Text()

	b.noteCurrency(rec)

	switch {
	case kind == "" || heading == "":
		// Layout or an empty placeholder level: keep descending.
	case isSectionKind(kind) && !hasSectionChildren(e):
		b.popTo(depth)
		b.addSection(doc, e, kind, heading)
		return
	default:
		b.push(depth, kind, parseHeading(kind, heading))
	}
	for _, c := range e.Children("LEVEL") {
		b.walk(doc, c)
	}
}

var currentThroughRe = regexp.MustCompile(`^Current through .*`)

func (b *Builder) noteCurrency(rec *alp.Elem) {
	if b.currentThrough != "" || rec == nil {
		return
	}
	for _, p := range rec.Children("PARA") {
		if s := currentThroughRe.FindString(p.Text()); s != "" {
			b.currentThrough = strings.TrimSuffix(strings.TrimSpace(s), ".")
			return
		}
	}
}

// parseHeading reads a level heading. A section that turns out to be a
// container of subsections still carries a section-style heading.
func parseHeading(kind, heading string) Heading {
	if isSectionKind(kind) {
		if h, ok := ParseSectionHeading(kind, heading); ok {
			return h
		}
	}
	return ParseContainerHeading(kind, heading)
}

// push replaces the ancestor stack at and below depth with a new level.
func (b *Builder) push(depth int, kind string, h Heading) {
	b.popTo(depth)
	node := &Node{Level: kind, Designator: h.Designator, Heading: h.Text, Status: h.Status}

	// The outermost undesignated level is the name of the code itself; it adds
	// nothing to a path such as "charter/chapter-11".
	slug := LevelSlug(kind, h.Designator, h.Text)
	if len(b.stack) == 0 && h.Designator == "" {
		slug = ""
	}
	if len(b.stack) == 0 {
		b.root = append(b.root, node)
	} else {
		parent := b.stack[len(b.stack)-1].node
		parent.Children = append(parent.Children, node)
	}
	b.stack = append(b.stack, frame{depth: depth, node: node, slug: slug})
}

func (b *Builder) popTo(depth int) {
	for len(b.stack) > 0 && b.stack[len(b.stack)-1].depth >= depth {
		b.stack = b.stack[:len(b.stack)-1]
	}
}

func hasSectionChildren(e *alp.Elem) bool {
	for _, c := range e.Children("LEVEL") {
		if isSectionKind(levelKinds[c.A("style-name")]) {
			return true
		}
	}
	return false
}

// titleDesignator returns the RCNY title number of the current position.
func (b *Builder) titleDesignator() string {
	for _, f := range b.stack {
		if f.node.Level == "title" && f.node.Designator != "" {
			return f.node.Designator
		}
	}
	return ""
}

func (b *Builder) addSection(doc *alp.Doc, e *alp.Elem, kind, heading string) {
	h, _ := ParseSectionHeading(kind, heading)
	rec := e.Child("RECORD")

	title := b.titleDesignator()
	cite := h.Designator
	if cite == "" {
		cite = destinationCite(rec)
	}

	sec := &Section{
		Code:    b.ds.Code,
		Cite:    cite,
		Heading: h.Text,
		Status:  h.Status,
		Path:    b.pathRefs(),
		Blocks:  []Block{},
		Source: Source{
			File:     doc.Name,
			RecordID: rec.A("id"),
			Version:  rec.A("version"),
		},
	}
	sec.Source.Sequence, _ = strconv.Atoi(rec.A("number"))
	if cite != "" {
		sec.ID = b.ds.ID(title, cite)
		sec.Citation = b.ds.CiteFormat(title, cite)
	}

	body := sectionBody(e)
	blocks, notes, history := readBody(body, b.ds.Outline)
	sec.Blocks, sec.Notes, sec.History = blocks, notes, history
	if history.Repealed || sec.Status == "repealed" {
		sec.Status = "repealed"
		sec.History.Repealed = true
	}
	sec.References = references(body, b.ds.Code)

	file := b.file(cite, h.Text, heading)
	sec.File = file
	if sec.ID == "" {
		sec.ID = b.ds.Dir + "/" + strings.TrimSuffix(path.Base(file), ".json")
	}

	node := &Node{Level: kind, Designator: cite, Heading: h.Text, Cite: cite, File: file, Status: sec.Status}
	if len(b.stack) == 0 {
		b.root = append(b.root, node)
	} else {
		parent := b.stack[len(b.stack)-1].node
		parent.Children = append(parent.Children, node)
	}
	b.sections = append(b.sections, sec)
}

// pathRefs snapshots the ancestor levels of the current position.
func (b *Builder) pathRefs() []Ref {
	refs := make([]Ref, 0, len(b.stack))
	for _, f := range b.stack {
		refs = append(refs, Ref{Level: f.node.Level, Designator: f.node.Designator, Heading: f.node.Heading})
	}
	return refs
}

// file returns the dataset-relative path of a section's JSON file, made unique
// within its directory.
func (b *Builder) file(cite, headingText, rawHeading string) string {
	dir := ""
	for _, f := range b.stack {
		if f.slug != "" {
			dir = path.Join(dir, f.slug)
		}
	}
	name := Slug(cite)
	if name == "" {
		name = Slug(headingText)
	}
	if name == "" {
		name = Slug(rawHeading)
	}
	if name == "" {
		name = "section"
	}
	p := path.Join(dir, name+".json")
	for i := 2; b.used[p]; i++ {
		p = path.Join(dir, name+"-"+strconv.Itoa(i)+".json")
	}
	b.used[p] = true
	return p
}

// sectionBody returns the layout level that holds a section's text.
func sectionBody(e *alp.Elem) *alp.Elem {
	for _, c := range e.Children("LEVEL") {
		if levelKinds[c.A("style-name")] == "" {
			return c
		}
	}
	return nil
}

func readBody(body *alp.Elem, outline Outline) ([]Block, []string, History) {
	var blocks []Block
	var notes []string
	history := History{}
	if body == nil {
		return []Block{}, nil, history
	}
	for _, rec := range body.Children("RECORD") {
		for _, para := range rec.Children("PARA") {
			text := para.Text()
			switch {
			case text == "":
			case IsHistoryNote(text):
				history = ParseHistory(text)
				continue
			case IsNote(text):
				notes = append(notes, text)
			default:
				blocks = append(blocks, textBlock(outline, text, len(blocks) == 0))
			}
			for _, t := range para.Descendants("TABLE") {
				blocks = append(blocks, Block{Type: "table", Rows: alp.Rows(t)})
			}
			for _, p := range para.Descendants("PICTURE") {
				blocks = append(blocks, Block{Type: "image", Src: path.Base(p.A("href")), Text: p.A("name")})
			}
		}
	}
	if blocks == nil {
		blocks = []Block{}
	}
	return blocks, notes, history
}

func textBlock(outline Outline, text string, first bool) Block {
	level, designator, rest := outline.Split(text)
	if level == "" && first {
		// An undivided section: its text runs on from the heading.
		return Block{Level: "section", Designator: "", Text: rest}
	}
	if level == "" {
		level = "paragraph"
	}
	return Block{Level: level, Designator: designator, Text: rest}
}

var citeLike = regexp.MustCompile(`^[0-9]+[0-9A-Za-z\-.]*$`)

func references(body *alp.Elem, self string) []Reference {
	if body == nil {
		return nil
	}
	var out []Reference
	seen := map[string]bool{}
	for _, l := range body.Descendants("LINK") {
		ref := Reference{}
		switch l.A("type") {
		case "Web":
			ref = Reference{Code: "external", URL: l.A("url")}
		default:
			cite := destinationName(l.A("destination-name"))
			if cite == "" {
				continue
			}
			ref = Reference{Code: infobaseCode(l.A("destination-infobase-uil"), self), Cite: cite}
		}
		key := ref.Code + "|" + ref.Cite + "|" + ref.URL
		if ref.Cite == "" && ref.URL == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, ref)
	}
	return out
}

// destinationName normalizes an anchor name onto a cite. RCNY anchors carry
// their location, e.g. "T68C010_10-25" is 68 RCNY § 10-25.
func destinationName(name string) string {
	if i := strings.LastIndex(name, "_"); i >= 0 {
		name = name[i+1:]
	}
	if !citeLike.MatchString(name) {
		return ""
	}
	return name
}

// infobaseCode maps the publisher's cross-infobase file name onto a code. An
// empty file name means the link stays within the current code.
func infobaseCode(uil, self string) string {
	switch {
	case uil == "":
		return self
	case strings.Contains(uil, "Charter"):
		return "charter"
	case strings.Contains(uil, "Admin"):
		return "administrative code"
	case strings.Contains(uil, "Rules"):
		return "rules"
	}
	return "external"
}

// destinationCite falls back to the anchor the publisher attached to a section
// heading when the heading itself carries no parsable cite.
func destinationCite(rec *alp.Elem) string {
	for _, d := range rec.Descendants("DESTINATION") {
		if cite := destinationName(d.A("name")); cite != "" {
			return cite
		}
	}
	return ""
}
