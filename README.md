# NYC Code Archive

A structured archive of New York City legal text, generated from the
[American Legal Publishing](https://codelibrary.amlegal.com/codes/newyorkcity/latest/overview)
XML exports.

| Dataset | Directory | Sections |
| --- | --- | --- |
| New York City Charter | [charter/](charter) | 770 |
| New York City Administrative Code | [administrative-code/](administrative-code) | 26,731 |
| Rules of the City of New York | [rules/](rules) | 8,219 |

Each provision is one JSON file, filed under the path its citation implies, so
a static file server over this repository is already an API:

```
administrative-code/title-16/chapter-4-g/16-497.json
charter/chapter-11/259.json
rules/title-43/chapter-10/10-06.json
```

Every dataset directory also holds:

* `index.json` — the whole table of contents as a tree of titles, chapters,
  subchapters, articles and sections, with the file path of each section.
* `manifest.json` — provenance: source URL, SHA-256 of the export that was
  parsed, the publisher's currency statement, and the generation date.

## Section format

```jsonc
{
  "id": "administrative-code/16-497",
  "code": "administrative code",
  "cite": "16-497",
  "citation": "NYC Admin. Code § 16-497",
  "file": "title-16/chapter-4-g/16-497.json",
  "heading": "Food donation web portal.",
  "path": [                              // ancestor levels, outermost first
    {"level": "title",   "designator": "16",  "heading": "Sanitation"},
    {"level": "chapter", "designator": "4-G", "heading": "Food Donation Web Portal"}
  ],
  "blocks": [                            // the text, one entry per division
    {"level": "subdivision", "designator": "a", "text": "Definitions. …"},
    {"type": "table", "rows": [["mayor:", "$6,158,000"]]}
  ],
  "notes": ["* Editor's note: …"],       // publisher apparatus, kept apart from the law
  "history": {                           // parsed from the note closing the section
    "added":    {"type": "local law", "year": 2017, "number": 176, "state": false},
    "amended":  null,
    "redesignated": null,
    "repealed": false,
    "effective": "2017-09-08",
    "events": [
      {"action": "added", "law": {"type": "local law", "year": 2017, "number": 176},
       "date": "2017-09-08", "effective": "2017-09-08"}
    ],
    "note": "(L.L. 2017/176, 9/8/2017, eff. 9/8/2017)"
  },
  "references": [{"code": "administrative code", "cite": "16-102"}],
  "source": {"file": "0-0-0-128390.xml", "record_id": "0-0-0-27125", "sequence": 32183, "version": "3"}
}
```

Notes on the shape:

* `blocks[].level` names the division the text carries, following the outline in
  the NYC drafting manual. The Charter and Administrative Code nest
  `subdivision (a.) > paragraph (1.) > subparagraph ((a)) > clause ((1)) >
  item ((A))`; the RCNY nests `subdivision ((a)) > paragraph ((1)) >
  subparagraph ((i)) > item ((A))`. A section with no divisions has a single
  block at level `section`.
* `history.added`, `history.amended` and `history.redesignated` carry the facts
  a bill-section recital needs: the law that last amended a provision, or the
  adding law if it was never amended, plus a redesignation that happened after
  the last amendment. `history.events` keeps every enactment in the note.
* `source` traces each value back to a record in the publisher's export, so any
  extraction question can be answered against the input.
* Cites are not unique everywhere — the Administrative Code has, for example,
  two sections numbered § 6-130. The second is filed as `6-130-2.json`, and both
  carry the editor's note explaining the collision.

## Regenerating

The XML exports are not checked in; they are ~125MB and are republished as the
codes change.

```sh
make fetch     # download the three exports into data/
make build     # rewrite charter/, administrative-code/ and rules/
make test
```

`nyccode build` rewrites each dataset directory from scratch, so provisions
repealed upstream disappear from the archive and `git diff` shows exactly what
the publisher changed.

Useful flags:

```sh
go run ./cmd/nyccode build -dataset rules   # one dataset
go run ./cmd/nyccode section 16-497         # print a section from the archive
```

## Layout

```
cmd/nyccode/         command line tool: fetch, build, section
internal/alp/        reader for the American Legal Publishing XML export
internal/law/        the archive's data model, parsing and output
data/                downloaded XML exports (not checked in)
```

The export splits a code into one XML document per chapter and repeats an
ancestor level only in the document where it begins, so documents have to be
read in publication order — recovered from the code-wide `RECORD/@number`
sequence — and the ancestor stack carried across them. `internal/alp` handles
that; `internal/law` turns the resulting tree into sections.
