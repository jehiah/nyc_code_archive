package law

import (
	"reflect"
	"testing"
)

func TestParseContainerHeading(t *testing.T) {
	tests := []struct {
		level, heading string
		want           Heading
	}{
		{"chapter", "Chapter 4-G: Food Donation Web Portal", Heading{Level: "chapter", Designator: "4-G", Text: "Food Donation Web Portal"}},
		{"title", "Title 16-A: [Commercial Waste Removal]", Heading{Level: "title", Designator: "16-A", Text: "[Commercial Waste Removal]"}},
		{"part", "Part 1 – Scope and Application", Heading{Level: "part", Designator: "1", Text: "Scope and Application"}},
		{"title", "NEW YORK CITY CHARTER", Heading{Level: "title", Text: "NEW YORK CITY CHARTER"}},
		{"chapter", "Chapter 8: Commercial Security Grant Program [Repealed]", Heading{Level: "chapter", Designator: "8", Text: "Commercial Security Grant Program [Repealed]", Status: "repealed"}},
	}
	for _, tt := range tests {
		if got := ParseContainerHeading(tt.level, tt.heading); got != tt.want {
			t.Errorf("ParseContainerHeading(%q) = %+v, want %+v", tt.heading, got, tt.want)
		}
	}
}

func TestParseSectionHeading(t *testing.T) {
	tests := []struct {
		heading  string
		wantCite string
		wantText string
		wantOK   bool
	}{
		{"§ 16-497 Food donation web portal.", "16-497", "Food donation web portal.", true},
		{"§ 11-602.1 Application of this subchapter.", "11-602.1", "Application of this subchapter.", true},
		{"§ 4-11* Content and Form of Language Access Plans.", "4-11", "Content and Form of Language Access Plans.", true},
		{"Section 265-a. Allocation of authorizations.", "265-a", "Allocation of authorizations.", true},
		{"Section 3009. Archives board. [Repealed]", "3009", "Archives board. [Repealed]", true},
		{"Section EC 80: General", "EC 80", "General", true},
		{"80.1 Title.", "80.1", "Title.", true},
		{"3.1.1. Definition.", "3.1.1", "Definition.", true},
		{"G303.2 Coastal high-hazard areas.", "G303.2", "Coastal high-hazard areas.", true},
		{"G.2.1 Structural requirements.", "G.2.1", "Structural requirements.", true},
		{"REFERENCE STANDARD RS 2 DEFINITIONS", "", "REFERENCE STANDARD RS 2 DEFINITIONS", false},
	}
	for _, tt := range tests {
		got, ok := ParseSectionHeading("section", tt.heading)
		if ok != tt.wantOK || got.Designator != tt.wantCite || got.Text != tt.wantText {
			t.Errorf("ParseSectionHeading(%q) = (%q, %q, %v), want (%q, %q, %v)",
				tt.heading, got.Designator, got.Text, ok, tt.wantCite, tt.wantText, tt.wantOK)
		}
	}
}

func TestOutlineSplit(t *testing.T) {
	tests := []struct {
		outline    Outline
		text       string
		level      string
		designator string
		rest       string
	}{
		{CodeOutline, "a. Definitions. As used in this chapter:", "subdivision", "a", "Definitions. As used in this chapter:"},
		{CodeOutline, "1. The term \u201cschool\u201d means a school.", "paragraph", "1", "The term \u201cschool\u201d means a school."},
		{CodeOutline, "(a)Any member of a species.", "subparagraph", "a", "Any member of a species."},
		{CodeOutline, "(2) identify by common name.", "clause", "2", "identify by common name."},
		{CodeOutline, "(B) A second item.", "item", "B", "A second item."},
		{CodeOutline, "No designator here.", "", "", "No designator here."},
		{RulesOutline, "(a)Application for certification.", "subdivision", "a", "Application for certification."},
		{RulesOutline, "(2) A numbered paragraph.", "paragraph", "2", "A numbered paragraph."},
		{RulesOutline, "(iii) A roman subparagraph.", "subparagraph", "iii", "A roman subparagraph."},
	}
	for _, tt := range tests {
		level, designator, rest := tt.outline.Split(tt.text)
		if level != tt.level || designator != tt.designator || rest != tt.rest {
			t.Errorf("Split(%q) = (%q, %q, %q), want (%q, %q, %q)",
				tt.text, level, designator, rest, tt.level, tt.designator, tt.rest)
		}
	}
}

func TestParseHistory(t *testing.T) {
	tests := []struct {
		note string
		want History
	}{
		{
			"(L.L. 2017/176, 9/8/2017, eff. 9/8/2017)",
			History{
				Added:     &LawRef{Type: "local law", Year: 2017, Number: 176},
				Effective: "2017-09-08",
				Events: []Event{
					{Action: "added", Law: &LawRef{Type: "local law", Year: 2017, Number: 176}, Date: "2017-09-08", Effective: "2017-09-08"},
				},
			},
		},
		{
			"(L.L. 2015/004, 1/8/2015, eff. 1/1/2015; Am. L.L. 2016/091, 6/28/2016, eff. 6/28/2016)",
			History{
				Added:     &LawRef{Type: "local law", Year: 2015, Number: 4},
				Amended:   &LawRef{Type: "local law", Year: 2016, Number: 91},
				Effective: "2016-06-28",
				Events: []Event{
					{Action: "added", Law: &LawRef{Type: "local law", Year: 2015, Number: 4}, Date: "2015-01-08", Effective: "2015-01-01"},
					{Action: "amended", Law: &LawRef{Type: "local law", Year: 2016, Number: 91}, Date: "2016-06-28", Effective: "2016-06-28"},
				},
			},
		},
		{
			"(Added City Record 4/1/2019, eff. 6/1/2019; amended City Record 12/9/2019, eff. 1/8/2020)",
			History{
				Added:     &LawRef{Type: "city record", Year: 2019},
				Amended:   &LawRef{Type: "city record", Year: 2019},
				Effective: "2020-01-08",
				Events: []Event{
					{Action: "added", Law: &LawRef{Type: "city record", Year: 2019}, Date: "2019-04-01", Effective: "2019-06-01"},
					{Action: "amended", Law: &LawRef{Type: "city record", Year: 2019}, Date: "2019-12-09", Effective: "2020-01-08"},
				},
			},
		},
		{
			"(Repealed City Record 11/26/2021, eff. 12/26/2021)",
			History{
				Repealed:  true,
				Effective: "2021-12-26",
				Events: []Event{
					{Action: "repealed", Law: &LawRef{Type: "city record", Year: 2021}, Date: "2021-11-26", Effective: "2021-12-26"},
				},
			},
		},
		{
			"(L.L. 2019/065, 3/24/2019, eff. 3/24/2019; Renum. L.L. 2020/080, 8/28/2020, eff. 8/28/2020)",
			History{
				Added:        &LawRef{Type: "local law", Year: 2019, Number: 65},
				Redesignated: &LawRef{Type: "local law", Year: 2020, Number: 80},
				Effective:    "2020-08-28",
				Events: []Event{
					{Action: "added", Law: &LawRef{Type: "local law", Year: 2019, Number: 65}, Date: "2019-03-24", Effective: "2019-03-24"},
					{Action: "renumbered", Law: &LawRef{Type: "local law", Year: 2020, Number: 80}, Date: "2020-08-28", Effective: "2020-08-28"},
				},
			},
		},
	}
	for _, tt := range tests {
		tt.want.Note = tt.note
		got := ParseHistory(tt.note)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("ParseHistory(%q):\n got %+v\nwant %+v", tt.note, got, tt.want)
		}
	}
}

func TestIsHistoryNote(t *testing.T) {
	yes := []string{
		"(L.L. 2017/176, 9/8/2017, eff. 9/8/2017)",
		"( Amended City Record 7/9/2015, eff. 8/8/2015 )",
		"(Added City Record 6/21/2018, eff. 7/21/2018)",
		"(Order Eff. 10/1/2019)",
	}
	no := []string{
		"(b)Any member, or any part derived from a member of an endangered species.",
		"(2)identify by common name such of the endangered species.",
		"Amended by local law in 2019.",
	}
	for _, s := range yes {
		if !IsHistoryNote(s) {
			t.Errorf("IsHistoryNote(%q) = false, want true", s)
		}
	}
	for _, s := range no {
		if IsHistoryNote(s) {
			t.Errorf("IsHistoryNote(%q) = true, want false", s)
		}
	}
}

func TestIsNote(t *testing.T) {
	if !IsNote("* Editor's note: there are two sections designated as § 6-130.") {
		t.Error("an asterisked editor's note should be recognized")
	}
	if IsNote("Editors of the report shall note the following.") {
		t.Error("ordinary text should not be treated as apparatus")
	}
}

func TestSlug(t *testing.T) {
	tests := map[string]string{
		"16-497":                     "16-497",
		"28-1101.1":                  "28-1101.1",
		"4-G":                        "4-g",
		"§ 11-602.1":                 "11-602.1",
		"Unconsolidated Local Laws":  "unconsolidated-local-laws",
		"[Commercial Waste Removal]": "commercial-waste-removal",
	}
	for in, want := range tests {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
	if got := LevelSlug("chapter", "4-G", "Food Donation Web Portal"); got != "chapter-4-g" {
		t.Errorf("LevelSlug = %q, want %q", got, "chapter-4-g")
	}
	if got := LevelSlug("chapter", "", "Preamble"); got != "preamble" {
		t.Errorf("LevelSlug = %q, want %q", got, "preamble")
	}
}
