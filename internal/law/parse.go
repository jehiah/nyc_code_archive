package law

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// containerHeading matches "Chapter 4-G: Food Donation Web Portal",
// "Title 16: Sanitation", "Part 1 – Scope and Application".
var containerHeading = regexp.MustCompile(`^(?i)(title|chapter|subchapter|subtitle|subpart|part|subarticle|article|appendix)\s+([^:.\x{2013}\x{2014}]{1,24}?)\s*[:.\x{2013}\x{2014}]\s*(.*)$`)

var (
	// "§ 16-497 Food donation web portal." (Administrative Code, RCNY)
	sectionSymbol = regexp.MustCompile(`^§+\s*([0-9A-Za-z\-.\x{2013}]+?)\*?\s+(.*)$`)
	// "Section 265-a. Allocation of authorizations..." (Charter)
	// "Section EC 80: General" (Electrical Code)
	sectionWord = regexp.MustCompile(`^(?i)section\s+((?:[A-Z]{1,3}\s+)?[0-9A-Za-z\-.]+?)\.?\s*[.:]\s*(.*)$`)
	// "80.1 Title." / "3.1.1. Definition." / "G303.2 Coastal high-hazard areas."
	// (Building, Fire, Electrical and appendix construction codes)
	sectionNumeric = regexp.MustCompile(`^([A-Z]{0,3}\.?[0-9]+(?:\.[0-9A-Za-z]+)+)\.?\s+(.*)$`)

	statusSuffix = regexp.MustCompile(`(?i)\[?\b(repealed|reserved|expired)\b\]?\.?$`)
)

// Heading is a parsed level heading.
type Heading struct {
	Level      string // title, chapter, ..., section
	Designator string // "16", "4-G", "16-497"
	Text       string // heading text with the designator removed
	Status     string // repealed, reserved, expired
}

// ParseContainerHeading splits a heading such as "Chapter 4-G: Food Donation Web
// Portal" into its level, designator and text. level is the fallback used when
// the heading carries no recognizable level word.
func ParseContainerHeading(level, heading string) Heading {
	h := Heading{Level: level, Text: heading}
	if m := containerHeading.FindStringSubmatch(heading); m != nil {
		h.Designator = strings.TrimSpace(m[2])
		h.Text = strings.TrimSpace(m[3])
	}
	h.Status = statusOf(heading)
	return h
}

// ParseSectionHeading splits a section heading into its cite and heading text.
// It reports whether a cite was found; headings such as "REFERENCE STANDARD RS
// 2 DEFINITIONS" have none.
func ParseSectionHeading(level, heading string) (Heading, bool) {
	h := Heading{Level: level, Text: heading, Status: statusOf(heading)}
	for _, re := range []*regexp.Regexp{sectionSymbol, sectionWord, sectionNumeric} {
		m := re.FindStringSubmatch(heading)
		if m == nil {
			continue
		}
		h.Designator = strings.TrimRight(strings.Join(strings.Fields(m[1]), " "), ".")
		h.Text = strings.TrimSpace(m[2])
		return h, true
	}
	return h, false
}

func statusOf(heading string) string {
	m := statusSuffix.FindStringSubmatch(heading)
	if m == nil {
		return ""
	}
	return strings.ToLower(m[1])
}

// Outline maps the leading numbering marks a block of section text can carry
// onto the level of the outline they mark. Entries are tried in order, so the
// more specific patterns come first. The XML frequently drops the space after
// the mark, so the patterns require only that some text follows.
type Outline []outlineRule

type outlineRule struct {
	level string
	re    *regexp.Regexp
}

// CodeOutline is the nesting used by the Charter and the Administrative Code,
// per the NYC drafting manual (rule 4.3): "a." subdivision, "1." paragraph,
// "(a)" subparagraph, "(1)" clause, "(A)" item.
var CodeOutline = Outline{
	{"item", regexp.MustCompile(`^\(([A-Z])\)\s*(\S.*)$`)},
	{"clause", regexp.MustCompile(`^\((\d+)\)\s*(\S.*)$`)},
	{"subparagraph", regexp.MustCompile(`^\(([a-z]{1,2})\)\s*(\S.*)$`)},
	{"paragraph", regexp.MustCompile(`^(\d+)\.\s*([A-Z(\x{201c}"].*)$`)},
	{"subdivision", regexp.MustCompile(`^([a-z]{1,2})\.\s*([A-Z(\x{201c}"].*)$`)},
}

// RulesOutline is the nesting used by the RCNY, where a rule divides into
// "(a)" subdivisions, "(1)" paragraphs, "(i)" subparagraphs and "(A)" items.
var RulesOutline = Outline{
	{"item", regexp.MustCompile(`^\(([A-Z])\)\s*(\S.*)$`)},
	{"paragraph", regexp.MustCompile(`^\((\d+)\)\s*(\S.*)$`)},
	{"subparagraph", regexp.MustCompile(`^\((i[ivx]+|[ivx]{2,})\)\s*(\S.*)$`)},
	{"subdivision", regexp.MustCompile(`^\(([a-z]{1,2})\)\s*(\S.*)$`)},
	{"paragraph", regexp.MustCompile(`^(\d+)\.\s*([A-Z(\x{201c}"].*)$`)},
	{"subdivision", regexp.MustCompile(`^([a-z]{1,2})\.\s*([A-Z(\x{201c}"].*)$`)},
}

// Split removes a leading designator from a block of text and reports the
// outline level it marks.
func (o Outline) Split(text string) (level, designator, rest string) {
	for _, d := range o {
		if m := d.re.FindStringSubmatch(text); m != nil {
			return d.level, m[1], strings.TrimSpace(m[2])
		}
	}
	return "", "", text
}

var (
	historyNote = regexp.MustCompile(`^\(\s*(?i:L\.L\.|L\.\d{4}|Added|Am\.|Amended|Repealed|Renum\.|Ren\.|Renumbered|Formerly|Derived|Order)`)
	localLaw    = regexp.MustCompile(`L\.L\.\s*(\d{4})/(\d+)`)
	stateLaw    = regexp.MustCompile(`L\.\s*(\d{4})/[Cc]h\.\s*(\d+)`)
	cityRecord  = regexp.MustCompile(`(?i)city record`)
	dateRe      = regexp.MustCompile(`(\d{1,2})/(\d{1,2})/(\d{4})`)
	effectiveRe = regexp.MustCompile(`(?i)eff\.\s*(\d{1,2}/\d{1,2}/\d{4})`)
)

// IsHistoryNote reports whether a block of text is the parenthetical
// legislative-history note that closes a section.
func IsHistoryNote(text string) bool {
	return strings.HasSuffix(text, ")") && historyNote.MatchString(text)
}

// ParseHistory reads a legislative-history note such as
// "(L.L. 2015/004, 1/8/2015, eff. 1/1/2015; Am. L.L. 2016/091, ...)" or
// "(Added City Record 4/1/2019, eff. 6/1/2019; amended City Record 12/9/2019)".
func ParseHistory(note string) History {
	h := History{Note: note}
	body := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(note), "("), ")")
	for i, chunk := range strings.Split(body, ";") {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}
		ev := parseEvent(chunk, i == 0)
		if ev == nil {
			continue
		}
		h.Events = append(h.Events, *ev)
		switch ev.Action {
		case "added":
			h.Added = ev.Law
		case "amended":
			h.Amended = ev.Law
			h.Redesignated = nil
		case "renumbered":
			h.Redesignated = ev.Law
		case "repealed":
			h.Repealed = true
		}
		if ev.Effective != "" {
			h.Effective = ev.Effective
		}
	}
	return h
}

func parseEvent(chunk string, first bool) *Event {
	ev := Event{Action: action(chunk, first)}
	switch {
	case localLaw.MatchString(chunk):
		m := localLaw.FindStringSubmatch(chunk)
		ev.Law = &LawRef{Type: "local law", Year: atoi(m[1]), Number: atoi(m[2])}
	case stateLaw.MatchString(chunk):
		m := stateLaw.FindStringSubmatch(chunk)
		ev.Law = &LawRef{Type: "state law", Year: atoi(m[1]), Number: atoi(m[2]), State: true}
	case cityRecord.MatchString(chunk):
		ev.Law = &LawRef{Type: "city record"}
	}
	if m := effectiveRe.FindStringSubmatch(chunk); m != nil {
		ev.Effective = isoDate(m[1])
		chunk = strings.Replace(chunk, m[0], "", 1)
	}
	if m := dateRe.FindString(chunk); m != "" {
		ev.Date = isoDate(m)
	}
	if ev.Law != nil && ev.Law.Year == 0 && ev.Date != "" {
		ev.Law.Year = atoi(ev.Date[:4])
	}
	if ev.Law == nil && ev.Date == "" && ev.Effective == "" {
		return nil
	}
	return &ev
}

func action(chunk string, first bool) string {
	switch lower := strings.ToLower(chunk); {
	case strings.HasPrefix(lower, "am"):
		return "amended"
	case strings.HasPrefix(lower, "repealed"):
		return "repealed"
	case strings.HasPrefix(lower, "ren"):
		return "renumbered"
	case strings.HasPrefix(lower, "added"):
		return "added"
	case first:
		return "added"
	default:
		return "amended"
	}
}

func isoDate(s string) string {
	m := dateRe.FindStringSubmatch(s)
	if m == nil {
		return ""
	}
	return fmt.Sprintf("%s-%02d-%02d", m[3], atoi(m[1]), atoi(m[2]))
}

func atoi(s string) int {
	n, _ := strconv.Atoi(strings.TrimLeft(s, "0"))
	return n
}

// editorialNote matches publisher apparatus. Such notes are often flagged with
// the asterisk or dagger that also appears on the heading they explain.
var editorialNote = regexp.MustCompile(`(?i)^[*\x{2020}\x{2021}\s]*(editor'?s note|editorial note|note:|\(repealed|\[repealed)`)

// IsNote reports whether a block of text is publisher apparatus rather than
// the text of the law.
func IsNote(text string) bool { return editorialNote.MatchString(text) }
