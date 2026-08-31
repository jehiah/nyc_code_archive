package law

// Section is one addressable provision of a code: a section of the Charter or
// Administrative Code, or a rule in the RCNY. One JSON file is written per
// Section, so a file server over the archive is an API.
type Section struct {
	// ID is stable and unique within the archive, e.g. "administrative-code/16-497".
	ID string `json:"id"`
	// Code names the dataset, e.g. "administrative code".
	Code string `json:"code"`
	// Cite is the section number as used in citations, e.g. "16-497".
	Cite string `json:"cite"`
	// Citation is the conventional full citation, e.g. "NYC Admin. Code § 16-497".
	Citation string `json:"citation"`
	// File is the path of this section's JSON file within its dataset.
	File    string   `json:"file"`
	Heading string   `json:"heading"`
	Status  string   `json:"status,omitempty"` // "repealed" or "reserved"
	Path    []Ref    `json:"path"`             // title/chapter/... ancestors
	Blocks  []Block  `json:"blocks"`
	Notes   []string `json:"notes,omitempty"` // editor's notes and other apparatus
	History History  `json:"history"`
	// References are cross-references the publisher marked up in the text.
	References []Reference `json:"references,omitempty"`
	Source     Source      `json:"source"`
}

// Ref identifies an ancestor level of a section.
type Ref struct {
	Level      string `json:"level"` // title, chapter, subchapter, article, ...
	Designator string `json:"designator,omitempty"`
	Heading    string `json:"heading,omitempty"`
}

// Block is one unit of section text. Level and Designator describe the
// numbering the text carries, following the outline of the NYC drafting manual
// (subdivision > paragraph > subparagraph > clause > item).
type Block struct {
	Type       string     `json:"type,omitempty"` // "" (text), "table", "image"
	Level      string     `json:"level,omitempty"`
	Designator string     `json:"designator"`
	Text       string     `json:"text"`
	Rows       [][]string `json:"rows,omitempty"` // Type == "table"
	Src        string     `json:"src,omitempty"`  // Type == "image"
}

// Reference is a cross-reference to another provision.
type Reference struct {
	Code string `json:"code"` // charter, administrative code, rules, external
	Cite string `json:"cite"`
	URL  string `json:"url,omitempty"`
}

// LawRef identifies an enactment that changed a section.
type LawRef struct {
	Type   string `json:"type"` // "local law", "state law", "city record", "order"
	Year   int    `json:"year,omitempty"`
	Number int    `json:"number,omitempty"`
	// State reports whether the enactment is a state law rather than a local
	// law. It is redundant with Type and kept for compatibility with consumers
	// of the original fixture.
	State bool `json:"state"`
}

// Event is one enactment recorded in a section's history note.
type Event struct {
	Action    string  `json:"action"` // added, amended, repealed, renumbered
	Law       *LawRef `json:"law,omitempty"`
	Date      string  `json:"date,omitempty"`      // enactment or publication, YYYY-MM-DD
	Effective string  `json:"effective,omitempty"` // YYYY-MM-DD
}

// History is the legislative history of a section, parsed from the parenthetical
// note the publisher appends to the section text.
//
// Added, Amended and Redesignated carry the facts needed to build a bill-section
// recital under the NYC drafting manual (rules 3.1.3-3.1.7): cite the law that
// last amended the provision, or the adding law if it was never amended, and
// cite a redesignation that happened after the last amendment alongside it.
type History struct {
	Added        *LawRef `json:"added"`
	Amended      *LawRef `json:"amended"`
	Redesignated *LawRef `json:"redesignated"`
	Repealed     bool    `json:"repealed"`
	Effective    string  `json:"effective,omitempty"`
	Events       []Event `json:"events,omitempty"`
	Note         string  `json:"note"`
}

// Source records where in the publisher's export a section came from, so that
// any value in the archive can be traced back to the input.
type Source struct {
	File     string `json:"file"`
	RecordID string `json:"record_id"`
	Sequence int    `json:"sequence"`
	Version  string `json:"version,omitempty"`
}

// Node is an entry in a dataset's index.json: either a container level with
// children, or a section with the path to its JSON file.
type Node struct {
	Level      string  `json:"level"`
	Designator string  `json:"designator,omitempty"`
	Heading    string  `json:"heading"`
	Cite       string  `json:"cite,omitempty"`
	File       string  `json:"file,omitempty"`
	Status     string  `json:"status,omitempty"`
	Children   []*Node `json:"children,omitempty"`
}

// Manifest is the provenance record written next to each dataset's index.
type Manifest struct {
	Code       string `json:"code"`
	Dataset    string `json:"dataset"`
	Source     string `json:"source"`
	SourceURL  string `json:"source_url"`
	Archive    string `json:"archive"`
	ArchiveSHA string `json:"archive_sha256"`
	// CurrentThrough is the publisher's currency statement, e.g. "Current
	// through Local Law 2026/134, enacted August 18, 2026".
	CurrentThrough string `json:"current_through,omitempty"`
	Generated      string `json:"generated"`
	Documents      int    `json:"documents"`
	Sections       int    `json:"sections"`
}
