package law

import "fmt"

// Dataset describes one of the three published NYC codes.
type Dataset struct {
	// Dir is the top level directory of the dataset in this repository.
	Dir string
	// Code is the value written to Section.Code.
	Code string
	// Title is the publisher's name for the code.
	Title string
	// Archive is the file name of the XML export under data/.
	Archive string
	// URL is where Archive is downloaded from.
	URL string
	// TitleInCite reports whether the RCNY-style title number is part of a
	// section's citation and identifier.
	TitleInCite bool
	// Outline is the designator nesting this code uses within a section.
	Outline Outline
	// CiteFormat renders a citation from the title designator and the cite.
	CiteFormat func(title, cite string) string
}

// Datasets are the three codes archived here, keyed by directory name.
var Datasets = []Dataset{
	{
		Dir:     "charter",
		Code:    "charter",
		Title:   "New York City Charter",
		Archive: "Charter_XML.zip",
		URL:     "https://files.amlegal.com/pdffiles/NewYorkCity/Charter/XML.zip",
		Outline: CodeOutline,
		CiteFormat: func(_, cite string) string {
			return "New York City Charter § " + cite
		},
	},
	{
		Dir:     "administrative-code",
		Code:    "administrative code",
		Title:   "New York City Administrative Code",
		Archive: "Admin_XML.zip",
		URL:     "https://files.amlegal.com/pdffiles/NewYorkCity/Admin/XML.zip",
		Outline: CodeOutline,
		CiteFormat: func(_, cite string) string {
			return "NYC Admin. Code § " + cite
		},
	},
	{
		Dir:         "rules",
		Code:        "rules",
		Title:       "Rules of the City of New York",
		Archive:     "Rules_XML.zip",
		URL:         "https://files.amlegal.com/pdffiles/NewYorkCity/Rules/XML.zip",
		TitleInCite: true,
		Outline:     RulesOutline,
		CiteFormat: func(title, cite string) string {
			if title == "" {
				return "RCNY § " + cite
			}
			return fmt.Sprintf("%s RCNY § %s", title, cite)
		},
	},
}

// DatasetByDir returns the dataset with the given directory name.
func DatasetByDir(dir string) (Dataset, bool) {
	for _, d := range Datasets {
		if d.Dir == dir {
			return d, true
		}
	}
	return Dataset{}, false
}

// ID returns the archive-wide identifier of a section.
func (d Dataset) ID(title, cite string) string {
	if d.TitleInCite && title != "" {
		return fmt.Sprintf("%s/%s/%s", d.Dir, title, cite)
	}
	return fmt.Sprintf("%s/%s", d.Dir, cite)
}
