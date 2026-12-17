# pyprintable: which characters may appear literal in a repr()

This directory answers one question and keeps the answer as data: **does this Go toolchain call printable
any character that the application's interpreter does not?** If it does, `repr()` of a text holding such
a character is spelled differently on the two sides, and that difference is visible in the body of a real
response - `str()` of a decoded value reaches the operation id of a pending journal (web.py :837), so
this is not a comment about taste.

The generated answer lives in `../printable_after_ucd14.go`, and `pytext.Printable` is the predicate the
application's three `repr()` implementations ask (`internal/catalog`, `internal/preview`,
`internal/webhttp` in github_backup-go) instead of `unicode.IsPrint`.

## What was measured, and on what

Two facts first, because they decide everything below (both printed by the tools here, not read off a
documentation page):

| side | how it was asked | result |
| --- | --- | --- |
| this repository's toolchain | `cd goscan; go run . version` | go1.27.4, `unicode.Version = 17.0.0` |
| the application's interpreter | `Get-Content -Raw pyscan\scan_printability.py \| ssh javrename "wsl -e /mnt/d/code/github_backup/.venv/Scripts/python.exe -u -" > out.hex.txt` (the VERSION line on its stderr) | CPython 3.11.9, `unicodedata.unidata_version = 14.0.0` |

Note that `/usr/bin/python3` on the same WSL host is CPython 3.12.3 with UCD **15.0.0**. It is a
different interpreter and answers a different question; only the interpreter named above is the reference
this port has to match.

The predicate itself was checked before the data was compared, so that a difference could not be a bug in
one of them: applying "not in Cc, Cf, Cs, Co, Cn, Zl, Zp, Zs - except U+0020" to a UnicodeData release
reproduces the printability answer exactly for both languages, on their own tables and on the releases
they do not ship (measured over all 1,114,112 code points, zero differences either way). So the rule is
shared; what differs is only the version of the character data each build embeds.

The two bitmaps (`goscan bitmap` and `pyscan/scan_printability.py`, one bit per code point, LSB first)
then give:

| comparison | printable on each side | newer-only | reference-only |
| --- | --- | --- | --- |
| go1.27.4 (UCD 17.0.0) vs CPython 3.11.9 (UCD 14.0.0) | 159,613 / 144,516 | **15,097 code points in 110 ranges** | **0** |
| same Go vs CPython 3.12.3 (UCD 15.0.0), for scale | 159,613 / 148,998 | 10,615 in 90 ranges | 0 |

Both directions are reported by `compare`, and it refuses to write the table when the second one is not
empty - a subtraction expresses only "the newer side lets something through", so the other direction
would need a different shape and has to be reasoned about first. Grouped by the release that first
assigned each character, the 15,097 are Unicode 15.0 (4,482), 15.1 (627), 16.0 (5,185), 17.0 (4,803);
the set is monotonic across versions, which is what makes subtracting the newer-only spans enough.

## Concrete spellings this explains

Measured on the app interpreter (`pyscan` is enough for the bitmap; these were read out of `repr()`):

| character | CPython 3.11.9 | a port asking `unicode.IsPrint` | after `pytext.Printable` |
| --- | --- | --- | --- |
| U+1FAE8 SHAKING FACE (assigned 15.0) | `'\U0001fae8'` | `'\U0001fae8'` is refused: raw emoji | escaped again, as the reference writes |
| U+20C1 SAUDI RIYAL SIGN (17.0) | `'\u20c1'` | the literal character | `'\u20c1'` |
| U+323B0, first of CJK Extension J (17.0) | `'\U000323b0'` | the literal character | `'\U000323b0'` |
| U+00A0 NBSP, U+200B ZWSP, U+0085 NEL | `\xa0`, `\u200b`, `\x85` | same | unchanged - these two never differed |
| U+FE0F VARIATION SELECTOR-16 (a mark) | literal | literal | unchanged |

The last two rows are the reason this cannot be "escape everything newer": the shared part of the sets
must keep answering exactly as it did, which the existing probes in
`evidence/gb_probe_unit17b.txt` cover and `github_backup-go/internal/catalog/strrepr_test.go` asserts.

One thing a table does not fix: a lone surrogate. Python can hold `\ud800` in a str and writes it that
way; a Go string cannot, so those octets stay in the WTF-8 form the reader kept and reach repr through
the code-point walking in `pytext.ScalarAt`. That path is measured separately and is not part of this
table.

## Regenerating

After a Go upgrade, or to compare against another interpreter:

```powershell
Set-Location D:\project_pytext
$tmp = "C:\Users\nisin\AppData\Local\Temp\opencode"

Set-Location pyprintable\goscan
go run . version                                    # say which tables this is
go run . bitmap > "$tmp\gb-go-printable.hex.txt"    # stdout only: the summary line belongs to stderr

Set-Location ..
Get-Content -Raw .\pyscan\scan_printability.py | ssh javrename `
  "wsl -e /mnt/d/code/github_backup/.venv/Scripts/python.exe -u -" > "$tmp\gb-py311-printable.hex.txt"

Set-Location .\compare
go run . "$tmp\gb-go-printable.hex.txt" "$tmp\gb-py311-printable.hex.txt" `
  ..\..\printable_after_ucd14.go "$tmp\gb-printable-newer-only.txt"
```

`compare` prints the two totals it read out of the files, both directions' counts, and what it wrote; it
exits non-zero when the reference-only direction is not empty. It also writes the versions it used into
the generated file - `generatedAgainstUnicodeVersion` and `generatedWithGoVersion`, from its own build -
and the package test that asks what THIS toolchain calls printable refuses to run against a table made
from other data (it names the fix rather than printing a thousand rows). Then run this package's tests:
`go test ./...`. They ask that the spans are sorted and do not overlap, that the table's own count
matches its spans, that a few characters from each side of the boundary spell as the reference spells
them, and that the whole range still answers 144,516 printable code points. The application's own tests
(`internal/catalog`, `internal/preview`, `internal/webhttp` in github_backup-go) are what notice a change
in how a character is spelled inside a response body.

Keep the generated file's header honest: it names the version Go had and the interpreter compared
against, both taken from the run - if you regenerate with another toolchain or another interpreter, the
header and this README should be updated with the numbers that run printed, not left describing the one
below.

This was run again on 2026-12-17, from this directory rather than the application's `tools/`, against
the same interpreter: go1.27.4 with `unicode.Version = 17.0.0` answered 159,613, CPython 3.11.9 with
unidata 14.0.0 answered 144,516, newer-only was 15,097 code points in 110 ranges and reference-only was
empty. The file it wrote matched the shipped one apart from the two version constants added in the same
change, so the moved generators work and the table is reproducible from this repository alone.
