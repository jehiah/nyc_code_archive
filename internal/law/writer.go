package law

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/jehiah/nyc_code_archive/internal/alp"
)

// Build reads the dataset's XML export from dataDir and writes the archive
// under outDir/<dataset dir>. The dataset directory is rewritten from scratch
// so that provisions removed upstream disappear from the archive.
func Build(ds Dataset, dataDir, outDir string, logf func(string, ...any)) (*Manifest, error) {
	archive := filepath.Join(dataDir, ds.Archive)
	sum, err := sha256File(archive)
	if err != nil {
		return nil, err
	}
	a, err := alp.OpenArchive(archive)
	if err != nil {
		return nil, err
	}
	defer a.Close()

	b := NewBuilder(ds)
	logf("%s: reading %d documents from %s", ds.Dir, a.Len(), ds.Archive)
	if err := a.Each(b.AddDoc); err != nil {
		return nil, err
	}

	dir := filepath.Join(outDir, ds.Dir)
	if err := resetDir(dir); err != nil {
		return nil, err
	}
	for _, sec := range b.Sections() {
		if err := writeJSON(filepath.Join(dir, filepath.FromSlash(sec.File)), sec); err != nil {
			return nil, err
		}
	}
	if err := writeJSON(filepath.Join(dir, "index.json"), b.Index()); err != nil {
		return nil, err
	}
	m := &Manifest{
		Code:           ds.Code,
		Dataset:        ds.Dir,
		Source:         "American Legal Publishing XML export of the " + ds.Title,
		SourceURL:      ds.URL,
		Archive:        ds.Archive,
		ArchiveSHA:     sum,
		CurrentThrough: b.CurrentThrough(),
		Generated:      time.Now().UTC().Format("2006-01-02"),
		Documents:      b.Documents(),
		Sections:       len(b.Sections()),
	}
	if err := writeJSON(filepath.Join(dir, "manifest.json"), m); err != nil {
		return nil, err
	}
	logf("%s: wrote %d sections", ds.Dir, len(b.Sections()))
	return m, nil
}

func resetDir(dir string) error {
	if _, err := os.Stat(filepath.Join(dir, "manifest.json")); err == nil {
		if err := os.RemoveAll(dir); err != nil {
			return err
		}
	} else if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("%s exists and was not written by this tool; refusing to replace it", dir)
	}
	return os.MkdirAll(dir, 0o755)
}

func writeJSON(name string, v any) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func sha256File(name string) (string, error) {
	f, err := os.Open(name)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
