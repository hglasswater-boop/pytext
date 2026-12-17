# pytext: Python's text answers, as a Go package

Answers four questions the way CPython answers them, so a port of a Python application can ask them
from several packages without each one deciding the rule on its own:

| file | the question | the reference answer it follows |
| --- | --- | --- |
| `characters.go` | how does a str count and split its characters? | an unpaired surrogate is ONE character and three octets; an overlong sequence names none. Positions in CPython's own messages are counted this way, so a Go `range` loop names the wrong position. |
| `printability.go` + `printable_after_ucd14.go` | which code points may appear literally inside a `repr()`? | `str.isprintable()`, which the application's interpreter decides with Unicode 14.0.0 data while Go embeds newer tables. The difference is a subtraction, and the table is generated. |
| `text.go` | what does `int()` accept as text? | the blanks it skips before digits (which are NOT `str.strip()`'s), Unicode decimal digits mapped to ASCII, and `_` only between digits. |
| `base64.go` | what does `base64.b64decode(text)` accept? | non-ASCII is refused before padding is looked at; non-alphabet characters are skipped; a leftover of one or two data characters is an error. |
| `utf8replace.go` | what does bytes become under `errors="replace"`? | one replacement character per maximal invalid subsequence, including a sequence truncated at the end. This is what a percent decoder does when it turns escaped bytes into text. |

Nothing here is Go's own behaviour wearing a Python name, and nothing here imports anything but the
standard library. The application this was cut out of is [github_backup-go](https://github.com/hglasswater-boop/github_backup-go);
its `internal/catalog`, `internal/preview` and `internal/webhttp` repr paths ask `Printable`, its
readers ask `Characters`, `ScalarAt` and `ReplaceInvalidUTF8`, and its settings and GitHub API paths ask
the integer reading. Comments in these files name those callers as `internal/<name>`.

## How the answers are held

The tests read measurements that live in this repository, so the package can be checked on its own:

| record | what it is |
| --- | --- |
| `evidence/gb_probe_pytext_decode.txt` | 2,231 byte sequences and what CPython 3.11.9 answered for each under `errors="replace"`, as hex. `decode_corpus_test.go` reads every row. |
| `evidence/gb_probe_pytext_extract.txt` | one measured call per line: `int()` over Unicode digits and the blanks around them, `base64.b64decode` shapes, the printable count and digest. First line names the interpreter that produced it. |
| `evidence/gb_probe_unit17b.txt`, `gb_probe_unit17c_printable.txt`, `gb_probe_unit15_storeb.txt` | the probe records the character-counting, repr-escaping and encoder-position rules were taken from, including the raw output of both interpreters. |
| `evidence/gb_probe_pytext_extract.py`, `gb_probe_pytext_decode.py` | the two probes that produced the records above. Running them again on the reference interpreter is how a row is re-measured rather than trusted: `python gb_probe_pytext_extract.py` prints one line per call, and the decode probe prints every case as hex so no shell between the two machines can reshape it. |
| `evidence/dot-unit17-independent-4511890/README.md` | the note that came with the independent oracle in `unit17_oracle_test.go`: the digest was derived from Perl's UnicodeData, with no input shared with this package's table. |

A test that only repeats the implementation is decoration, so each rule was mutation-checked after it was
written - one line of the implementation changed, and the matching test had to fail. All six were caught
at the commit that added these tests:

| change | what noticed |
| --- | --- |
| the printability table ignored (`occupies(nil, ...)`) | the count becomes 159,613 where the reference answered 144,516 |
| `_` refused inside digits (the integer pattern tightened) | `int("1_0")`, which the reference answers 10 |
| astral Nd digits not mapped | `int("\U0001d7ce1")`, which the reference answers 1 |
| leftover base64 octets accepted | `aGVsbG8` and `a`, which the reference refuses |
| non-ASCII base64 not refused | `\u00e9`, which the reference refuses before looking at padding |
| a truncated UTF-8 sequence replaced per byte | 12 of the 2,231 measured sequences, including the three-lead forms whose second byte carries the constraint |

## Regenerating the printability table

Go ships newer Unicode data than the application's interpreter, and that difference changes how `repr()`
spells a character - which reaches the body of a real response, because `str()` of a decoded value ends
up in a pending journal. `pyprintable/` holds the two scanners, the comparison that writes
`printable_after_ucd14.go`, and the duty list: **whenever this toolchain is upgraded, re-run both
scanners and name both versions**. The comparison refuses to write when the older side knows something
the newer one does not, because a subtraction cannot express that direction.

The generated file also carries what it was made from:

```go
const (
	generatedAgainstUnicodeVersion = "17.0.0"
	generatedWithGoVersion         = "go1.27.4"
)
```

`version_pairing_test.go` refuses to run the checks that ask what THIS toolchain calls printable while
the build carries other data, and names the fix instead - regenerate, or build with the toolchain above.
That is why `go.mod` names a toolchain rather than a minimum: the answer here is a subtraction against
one release of the Unicode tables. Re-running the generators on go1.27.4 reproduced the shipped table
exactly (159,613 vs 144,516, newer-only 15,097 in 110 ranges, reference-only empty), so the moved
tooling is verified end to end and not only copied.

## Running it

```sh
go test ./...                 # the measured records above are read from evidence/
go vet ./...
go build ./pyprintable/goscan ./pyprintable/compare
```

To re-measure any row against the reference rather than trusting the file, run the generator scripts on
that interpreter: `pyprintable/pyscan/scan_printability.py` prints the printable bitmap, and
`evidence/*.py`-style one-liners are quoted in the files they produced. The reference interpreter is the
one the application runs - CPython 3.11.9 with `unicodedata.unidata_version = 14.0.0`. Another Python on
the same machine answers other questions and is not the reference here.

## Versioning

Consumers pin a pseudo-version or tag of `main`. A release is only meaningful together with the gates of
the repository that calls this one, since a moved answer here shows up there as a changed response body.
