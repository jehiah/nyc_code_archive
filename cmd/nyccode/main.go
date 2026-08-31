// Command nyccode maintains the archive of NYC legal text in this repository.
//
//	nyccode fetch            download the publisher's XML exports into data/
//	nyccode build            rebuild charter/, administrative-code/ and rules/
//	nyccode section <cite>   print one section from the built archive
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/jehiah/nyc_code_archive/internal/law"
)

func main() {
	log.SetFlags(0)
	fs := flag.NewFlagSet("nyccode", flag.ExitOnError)
	dataDir := fs.String("data", "data", "directory holding the XML exports")
	outDir := fs.String("out", ".", "repository root to write datasets into")
	only := fs.String("dataset", "", "limit to one dataset: charter, administrative-code or rules")
	quiet := fs.Bool("quiet", false, "suppress progress output")
	fs.Usage = func() {
		fmt.Fprint(os.Stderr, "usage: nyccode [flags] <fetch|build|section> [args]\n\n")
		fs.PrintDefaults()
	}
	if len(os.Args) < 2 {
		fs.Usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	if err := fs.Parse(os.Args[2:]); err != nil {
		os.Exit(2)
	}

	logf := log.Printf
	if *quiet {
		logf = func(string, ...any) {}
	}

	var err error
	switch cmd {
	case "fetch":
		err = fetch(*dataDir, datasets(*only), logf)
	case "build":
		err = build(*dataDir, *outDir, datasets(*only), logf)
	case "section":
		err = section(*outDir, datasets(*only), fs.Args())
	default:
		fs.Usage()
		os.Exit(2)
	}
	if err != nil {
		log.Fatalf("nyccode %s: %v", cmd, err)
	}
}

func datasets(only string) []law.Dataset {
	if only == "" {
		return law.Datasets
	}
	ds, ok := law.DatasetByDir(only)
	if !ok {
		log.Fatalf("unknown dataset %q", only)
	}
	return []law.Dataset{ds}
}

func fetch(dataDir string, sets []law.Dataset, logf func(string, ...any)) error {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return err
	}
	for _, ds := range sets {
		logf("fetching %s", ds.URL)
		if err := download(ds.URL, filepath.Join(dataDir, ds.Archive)); err != nil {
			return fmt.Errorf("%s: %w", ds.Archive, err)
		}
	}
	return nil
}

func download(url, dest string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, resp.Status)
	}
	tmp := dest + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dest)
}

func build(dataDir, outDir string, sets []law.Dataset, logf func(string, ...any)) error {
	for _, ds := range sets {
		m, err := law.Build(ds, dataDir, outDir, logf)
		if err != nil {
			return err
		}
		logf("%s: %s", ds.Dir, m.CurrentThrough)
	}
	return nil
}

// section prints the JSON for a cite, e.g. "nyccode section 16-497". It is the
// smallest possible demonstration that the archive answers section lookups.
func section(outDir string, sets []law.Dataset, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: nyccode section <cite>")
	}
	cite := strings.TrimPrefix(args[0], "§")
	for _, ds := range sets {
		var index []*law.Node
		b, err := os.ReadFile(filepath.Join(outDir, ds.Dir, "index.json"))
		if err != nil {
			continue
		}
		if err := json.Unmarshal(b, &index); err != nil {
			return err
		}
		if file := findCite(index, cite); file != "" {
			raw, err := os.ReadFile(filepath.Join(outDir, ds.Dir, filepath.FromSlash(file)))
			if err != nil {
				return err
			}
			os.Stdout.Write(raw)
			return nil
		}
	}
	return fmt.Errorf("no section %s in the archive", cite)
}

func findCite(nodes []*law.Node, cite string) string {
	for _, n := range nodes {
		if n.File != "" && n.Cite == cite {
			return n.File
		}
		if f := findCite(n.Children, cite); f != "" {
			return f
		}
	}
	return ""
}
