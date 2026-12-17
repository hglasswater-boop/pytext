// compare takes the two bitmaps pyprintable scans and writes the table pytext holds, after saying
// what differs in BOTH directions. Only the first direction can become an exclusion list - points the
// newer side calls printable that the reference does not - so a non-empty second direction is an error
// this program prints rather than silently folding into a file, because it would mean the newer side is
// missing something the reference lets through and subtraction cannot express that.
//
//	compare <newer.hex> <reference.hex> <out.go> [ranges.txt]
//
// The README of this directory has the commands that make the two inputs.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"runtime"
	"strings"
	"unicode"
)

const max = 0x110000

// codeRun is one span of code points where the two answers differ.
type codeRun struct {
	first int
	last  int
}

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "usage: compare <newer.hex> <reference.hex> <out.go> [ranges.txt]\n")
		os.Exit(2)
	}

	newer := readBits(os.Args[1])
	reference := readBits(os.Args[2])

	excluded, onlyReference, forwards, backwards := difference(newer, reference)

	fmt.Printf("newer=%s (%d printable)\n", os.Args[1], countTrue(newer))
	fmt.Printf("reference=%s (%d printable)\n", os.Args[2], countTrue(reference))
	fmt.Printf("newer-only=%d code points in %d ranges\n", forwards, len(excluded))
	fmt.Printf("reference-only=%d code points in %d ranges\n", backwards, len(onlyReference))

	if len(onlyReference) > 0 {
		fmt.Println("the reference calls printable characters the newer side does not; no subtraction")
		fmt.Println("expresses that, so they must be reasoned about by hand first:")

		for _, one := range onlyReference {
			fmt.Printf("  %04x..%04x\n", one.first, one.last)
		}

		os.Exit(1)
	}

	if err := writeTable(os.Args[3], excluded, forwards); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("wrote %s: %d ranges over %d code points\n", os.Args[3], len(excluded), forwards)

	if len(os.Args) > 4 {
		if err := writeRuns(os.Args[4], excluded, forwards); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		fmt.Printf("wrote %s\n", os.Args[4])
	}
}

// difference walks both bitmaps once and answers the two directions as runs, with their totals.
func difference(newer, reference []byte) ([]codeRun, []codeRun, int, int) {
	excluded := []codeRun{}
	onlyReference := []codeRun{}

	forwards := 0
	backwards := 0

	runFirst := -1
	otherFirst := -1

	for code := 0; code <= max; code++ {
		higher := code < max && getBit(newer, code) && !getBit(reference, code)
		lower := code < max && !getBit(newer, code) && getBit(reference, code)

		if higher {
			forwards++

			if runFirst < 0 {
				runFirst = code
			}
		} else if runFirst >= 0 {
			excluded = append(excluded, codeRun{first: runFirst, last: code - 1})

			runFirst = -1
		}

		if lower {
			backwards++

			if otherFirst < 0 {
				otherFirst = code
			}
		} else if otherFirst >= 0 {
			onlyReference = append(onlyReference, codeRun{first: otherFirst, last: code - 1})

			otherFirst = -1
		}
	}

	return excluded, onlyReference, forwards, backwards
}

// readBits takes the hex form both scanners write: one bit per code point, LSB first within each byte,
// wrapped to any width, so the whitespace is joined before decoding.
func readBits(path string) []byte {
	text, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
		os.Exit(1)
	}

	cleaned := strings.Join(strings.Fields(string(text)), "")

	if len(cleaned) != (max/8)*2 {
		fmt.Fprintf(os.Stderr, "%s: expected %d hex characters, got %d\n", path, (max/8)*2, len(cleaned))
		os.Exit(1)
	}

	bits, err := hex.DecodeString(cleaned)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
		os.Exit(1)
	}

	return bits
}

func getBit(bits []byte, code int) bool {
	return bits[code>>3]&(1<<uint(code&7)) != 0
}

func countTrue(bits []byte) int {
	count := 0

	for code := 0; code < max; code++ {
		if getBit(bits, code) {
			count++
		}
	}

	return count
}

// writeTable writes the Go source this package reads for its printability answer. The runs come out of
// difference in ascending order already; pytext's own test asks that they are sorted and do not overlap
// before it trusts them.
func writeTable(path string, runs []codeRun, total int) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}

	defer file.Close()

	out := bufio.NewWriter(file)

	if _, err = out.WriteString(tableHeader); err != nil {
		return err
	}

	for _, one := range runs {
		if _, err = fmt.Fprintf(out, "\t{first: 0x%06x, last: 0x%06x},\n", one.first, one.last); err != nil {
			return err
		}
	}

	if _, err := fmt.Fprintf(out, "}\n\n// unassignedHereCount is what this table covers, written so a test can ask the number the run\n"+
		"// printed rather than recounting spans.\nconst unassignedHereCount = %d\n", total); err != nil {
		return err
	}

	// The two versions are written from the run that made the file, not remembered from an earlier one.
	// They exist because a subtraction is only valid against the data it was computed from: a later
	// toolchain may call a code point printable that this one did not, and then repr() would write a
	// character the reference escapes while every test here still looked self-consistent. The package
	// tests refuse to answer until the table and the build name the same Unicode release, which is the
	// pairing pyprintable/README.md asks for turned into something a machine enforces.
	if _, err := fmt.Fprintf(out, "\n// generatedAgainstUnicodeVersion and generatedWithGoVersion are the data and the toolchain\n"+
		"// this subtraction was computed with. A test refuses to trust these spans when the build it is\n"+
		"// running in names anything else: re-run the commands in pyprintable/README.md and let the\n"+
		"// generator rewrite this file, or build with the toolchain named here.\n"+
		"const (\n\t%-*s = %q\n\t%-*s = %q\n)\n",
		len("generatedAgainstUnicodeVersion"), "generatedAgainstUnicodeVersion", unicode.Version,
		len("generatedAgainstUnicodeVersion"), "generatedWithGoVersion", runtime.Version()); err != nil {
		return err
	}

	// Without this the file ends wherever bufio's buffer ended - four kilobytes, which on a table of
	// this size is a truncated literal that does not parse.
	return out.Flush()
}

const tableHeader = "// printable_after_ucd14.go is GENERATED by pyprintable/compare. Do not edit it.\n" +
	"//\n// Every span below is a set of code points that the Unicode tables Go was built with call\n" +
	"// printable while the application's interpreter does not - CPython 3.11.9, whose\n" +
	"// unicodedata.unidata_version is 14.0.0. They are the characters assigned after 14.0, which that\n" +
	"// interpreter still counts as unassigned, and str.isprintable() of an unassigned character is\n" +
	"// false. The rule itself is the same in both languages; only the version of the data differs, and\n" +
	"// the comparison that produced this file ran both directions and found nothing the other way.\n" +
	"// pyprintable/README.md holds the commands, the counts measured, and what to do when a Go\n" +
	"// upgrade changes them. pytext.Printable subtracts these from Go's answer so that repr() spells a\n" +
	"// text as the reference does rather than as this toolchain's tables would.\n" +
	"\npackage pytext\n\n" +
	"// unassignedInUnicode14 are the spans, ascending by their first code point and not overlapping.\n" +
	"var unassignedInUnicode14 = []codePointRun{\n"

func writeRuns(path string, runs []codeRun, total int) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}

	defer file.Close()

	out := bufio.NewWriter(file)

	if _, err = fmt.Fprintf(out, "# code points the newer side calls printable and the reference does not\n"+
		"# %d ranges, %d code points, ascending\n", len(runs), total); err != nil {
		return err
	}

	for _, one := range runs {
		if _, err = fmt.Fprintf(out, "%04x %04x newer_only\n", one.first, one.last); err != nil {
			return err
		}
	}

	return out.Flush()
}
