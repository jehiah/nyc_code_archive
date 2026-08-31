package alp
package alp

import (
	"reflect"
	"strings"
	"testing"
)

const sample = `<?xml version="1.0" encoding="UTF-8"?>
<DOCUMENT source-infobase-title="New York City Charter">
	<LEVEL style-name="Section" level-depth="3">
		<RECORD id="0-0-0-1" number="42" version="7">
			<HEADING>&#167; 16-497 Food donation web portal.</HEADING>
			<PARA>The term &#8220;waste&#8221;<LINEBRK/>means discarded
			material. <HIGHLIGHTER name="ALP">[ALP S-017]</HIGHLIGHTER></PARA>
			<PARA>Fees:<TABLE><ROW><COL><PARA>mayor:</PARA></COL><COL><PARA>$6,158,000 </PARA></COL></ROW></TABLE></PARA>
		</RECORD>
	</LEVEL>
</DOCUMENT>`

func parse(t *testing.T) *Elem {
	t.Helper()
	root, err := Parse(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestParseTree(t *testing.T) {
	root := parse(t)
	if root.Name != "DOCUMENT" || root.A("source-infobase-title") != "New York City Charter" {
		t.Fatalf("root = %q %v", root.Name, root.Attr)
	}
	rec := root.Child("LEVEL").Child("RECORD")
	if rec.A("number") != "42" {
		t.Errorf("RECORD number = %q", rec.A("number"))
	}
	if got := rec.Child("HEADING").Text(); got != "§ 16-497 Food donation web portal." {
		t.Errorf("HEADING = %q", got)
	}
}

// Text drops publisher furniture and collapses the layout markup that the
// export uses in place of real paragraph structure.
func TestText(t *testing.T) {
	paras := parse(t).Child("LEVEL").Child("RECORD").Children("PARA")
	if got, want := paras[0].Text(), "The term “waste” means discarded material."; got != want {
		t.Errorf("Text = %q, want %q", got, want)
	}
	if got, want := paras[1].Text(), "Fees:"; got != want {
		t.Errorf("Text with a table = %q, want %q", got, want)
	}
}

func TestRows(t *testing.T) {
	table := parse(t).Descendants("TABLE")[0]
	want := [][]string{{"mayor:", "$6,158,000"}}
	if got := Rows(table); !reflect.DeepEqual(got, want) {
		t.Errorf("Rows = %v, want %v", got, want)
	}
}

func TestTextOfNilElement(t *testing.T) {
	if got := parse(t).Child("MISSING").Text(); got != "" {
		t.Errorf("Text of a missing element = %q", got)
	}
}
