package law

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/jehiah/nyc_code_archive/internal/alp"
)

func buildTestdata(t *testing.T, names ...string) *Builder {
	t.Helper()
	ds, _ := DatasetByDir("administrative-code")
	b := NewBuilder(ds)
	for _, name := range names {
		f, err := os.Open(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		root, err := alp.Parse(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if err := b.AddDoc(&alp.Doc{Name: name, Root: root}); err != nil {
			t.Fatal(err)
		}
	}
	return b
}

func TestBuilderSection(t *testing.T) {
	b := buildTestdata(t, "title-16-chapter-1.xml")
	if len(b.Sections()) != 1 {
		t.Fatalf("got %d sections, want 1", len(b.Sections()))
	}
	sec := b.Sections()[0]

	if sec.ID != "administrative-code/16-101" {
		t.Errorf("ID = %q", sec.ID)
	}
	if sec.Citation != "NYC Admin. Code § 16-101" {
		t.Errorf("Citation = %q", sec.Citation)
	}
	if sec.File != "title-16/chapter-1/16-101.json" {
		t.Errorf("File = %q", sec.File)
	}
	if sec.Heading != "Definitions." {
		t.Errorf("Heading = %q", sec.Heading)
	}
	wantPath := []Ref{
		{Level: "title", Designator: "16", Heading: "Sanitation"},
		{Level: "chapter", Designator: "1", Heading: "Department of Sanitation"},
	}
	if !reflect.DeepEqual(sec.Path, wantPath) {
		t.Errorf("Path = %+v, want %+v", sec.Path, wantPath)
	}

	wantBlocks := []Block{
		{Level: "subdivision", Designator: "a", Text: "Definitions. As used in this chapter:"},
		{Level: "paragraph", Designator: "1", Text: "The term “waste” means discarded material."},
	}
	if !reflect.DeepEqual(sec.Blocks, wantBlocks) {
		t.Errorf("Blocks = %+v, want %+v", sec.Blocks, wantBlocks)
	}
	if len(sec.Notes) != 1 {
		t.Errorf("Notes = %q, want the editor's note", sec.Notes)
	}
	if sec.History.Added == nil || sec.History.Added.Number != 176 {
		t.Errorf("History.Added = %+v", sec.History.Added)
	}
	wantRefs := []Reference{{Code: "administrative code", Cite: "16-102"}}
	if !reflect.DeepEqual(sec.References, wantRefs) {
		t.Errorf("References = %+v, want %+v", sec.References, wantRefs)
	}
	if sec.Source.File != "title-16-chapter-1.xml" || sec.Source.RecordID != "0-0-0-102" || sec.Source.Sequence != 3 {
		t.Errorf("Source = %+v", sec.Source)
	}
}

// The export only repeats an ancestor level in the document where it begins, so
// a chapter that arrives in a later document must inherit the standing title.
func TestBuilderInheritsAncestorsAcrossDocuments(t *testing.T) {
	b := buildTestdata(t, "title-16-chapter-1.xml", "chapter-4-g.xml")
	if len(b.Sections()) != 2 {
		t.Fatalf("got %d sections, want 2", len(b.Sections()))
	}
	sec := b.Sections()[1]
	want := []Ref{
		{Level: "title", Designator: "16", Heading: "Sanitation"},
		{Level: "chapter", Designator: "4-G", Heading: "Food Donation Web Portal"},
		{Level: "section", Designator: "EC 80", Heading: "General"},
	}
	if !reflect.DeepEqual(sec.Path, want) {
		t.Errorf("Path = %+v, want %+v", sec.Path, want)
	}
	// A section that contains subsections is a container: its subsections
	// become the addressable provisions, filed beneath it.
	if sec.File != "title-16/chapter-4-g/section-ec-80/80.1.json" {
		t.Errorf("File = %q", sec.File)
	}
	wantBlocks := []Block{
		{Level: "section", Text: "The fees are as follows:"},
		{Type: "table", Rows: [][]string{{"mayor:", "$6,158,000"}, {"comptroller:", "$3,850,000"}}},
	}
	if !reflect.DeepEqual(sec.Blocks, wantBlocks) {
		t.Errorf("Blocks = %+v, want %+v", sec.Blocks, wantBlocks)
	}
}

func TestBuilderIndex(t *testing.T) {
	b := buildTestdata(t, "title-16-chapter-1.xml", "chapter-4-g.xml")
	index := b.Index()
	if len(index) != 1 || index[0].Designator != "16" {
		t.Fatalf("index roots = %+v, want a single Title 16", index)
	}
	chapters := index[0].Children
	if len(chapters) != 2 {
		t.Fatalf("got %d chapters, want 2", len(chapters))
	}
	if got := chapters[0].Children[0].File; got != "title-16/chapter-1/16-101.json" {
		t.Errorf("indexed file = %q", got)
	}
}

// Two provisions can legitimately carry the same cite; neither may be lost.
func TestBuilderUniqueFiles(t *testing.T) {
	b := buildTestdata(t, "title-16-chapter-1.xml", "title-16-chapter-1.xml")
	if got := b.Sections()[1].File; got != "title-16/chapter-1/16-101-2.json" {
		t.Errorf("duplicate cite filed at %q", got)
	}
}
