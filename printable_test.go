package pytext

import (
	"testing"
	"unicode"
)

// The expectations below are answers read out of CPython 3.11.9, the interpreter under which the
// application runs (/mnt/d/code/github_backup/.venv/Scripts/python.exe, unicodedata.unidata_version
// 14.0.0), recorded in evidence/gb_probe_unit17c_printable.txt together with the two version
// lines and the counts the bitmaps produced. The matching Go-side booleans are printed by
// pyprintable/goscan probe, run here, so each row says both what the reference answered and where
// this toolchain used to disagree. Nothing about a SHARED row comes from reasoning about categories:
// these are measured values, and keeping them is what the subtraction must not disturb.

func TestPrintableAnswersWhatTheApplicationsInterpreterAnswers(t *testing.T) {
	cases := []struct {
		name string
		code int
		want bool
	}{
		// Both sides agree on these, and on characters older than either table nothing may change.
		{name: "the ASCII space stays printable", code: 0x20, want: true},
		{name: "a letter is printable", code: 'a', want: true},
		{name: "NUL is not printable", code: 0x00, want: false},
		{name: "a vertical tab is not printable", code: 0x0b, want: false},
		{name: "delete is not printable", code: 0x7f, want: false},
		{name: "C1 control U+0085 is not printable", code: 0x85, want: false},
		{name: "no-break space is not printable", code: 0xa0, want: false},
		{name: "zero width space is not printable", code: 0x200b, want: false},
		{name: "line separator is not printable", code: 0x2028, want: false},
		{name: "narrow no-break space is not printable", code: 0x202f, want: false},
		// A combining mark and a variation selector are marks: the reference writes them literally.
		{name: "a combining mark stays printable", code: 0x300, want: true},
		{name: "a variation selector stays printable", code: 0xfe0f, want: true},
		{name: "the halfwidth hangul filler stays printable", code: 0xffa0, want: true},
		{name: "an astral emoji stays printable", code: 0x1f600, want: true},
		// Unassigned, private use, noncharacters and surrogates: unprintable in both, at every version.
		{name: "an unassigned BMP point is not printable", code: 0x378, want: false},
		{name: "a surrogate is not printable", code: 0xd800, want: false},
		{name: "private use is not printable", code: 0xe000, want: false},
		{name: "U+FFFF is not printable", code: 0xffff, want: false},
		{name: "the last point of plane 16 is not printable", code: 0x10fffd, want: false},

		// The characters assigned after 14.0. unicode.IsPrint answers true for every one of these
		// (goscan probe, on go1.27.4 with unicode.Version 17.0.0); the reference answers false because
		// it still counts them unassigned, and that is the answer repr() has to produce.
		{name: "the first span's first code point is newer than the reference", code: 0x88f, want: false},
		{name: "the point below that span keeps its own answer", code: 0x88e, want: true},
		{name: "a single-point span excludes only itself", code: 0x897, want: false},
		{name: "the point after such a span is untouched", code: 0x898, want: true},
		{name: "SAUDI RIYAL SIGN is excluded", code: 0x20c1, want: false},
		{name: "the currency sign before it is still printable", code: 0x20c0, want: true},
		{name: "the point after it stays unprintable without the table", code: 0x20c2, want: false},
		{name: "SHAKING FACE is excluded", code: 0x1fae8, want: false},
		{name: "the last of CJK Extension H is excluded", code: 0x323af, want: false},
		{name: "the first of CJK Extension J is excluded", code: 0x323b0, want: false},
		{name: "the last code point of the table is excluded", code: 0x33479, want: false},
		{name: "what follows the table is not in it", code: 0x3347a, want: false},
	}

	for _, one := range cases {
		t.Run(one.name, func(t *testing.T) {
			if got := Printable(one.code); got != one.want {
				t.Errorf("U+%04X: Printable answered %v, the reference interpreter answered %v", one.code, got, one.want)
			}
		})
	}
}

// TestPrintableOnlyChangesWhatTheTableLists asks the one property that makes the table safe to subtract:
// outside its spans the answer stays whatever Go's tables give, and inside them every point really was
// one this toolchain called printable - a span holding something unprintable would mean the difference
// had run the other way, which pyprintable/compare refuses rather than writing. The first part is
// close to restating the implementation, so read it as a guard against a rewrite that drops the guard;
// the measured rows above are what pins the content.
func TestPrintableOnlyChangesWhatTheTableLists(t *testing.T) {
	// Both halves of this compare against what THIS toolchain's tables say, so they are only a check
	// while the build carries the data the spans were computed from (see version_pairing_test.go).
	requiresMatchingUnicodeData(t)

	for code := 0; code <= 0x10ffff; code++ {
		want := unicode.IsPrint(rune(code)) && !occupies(unassignedInUnicode14, code)

		if got := Printable(code); got != want {
			t.Fatalf("U+%04X: answered %v, expected %v (Go printable %v)", code, got, want, unicode.IsPrint(rune(code)))
		}
	}

	excluded := 0

	for _, span := range unassignedInUnicode14 {
		for code := span.first; code <= span.last; code++ {
			excluded++

			if !unicode.IsPrint(rune(code)) {
				t.Errorf("U+%04X is listed as a character this toolchain calls printable, but it does not", code)
			}

			if Printable(code) {
				t.Errorf("U+%04X is listed, so Printable must refuse it", code)
			}
		}
	}

	if excluded != unassignedHereCount {
		t.Errorf("the spans cover %d code points, the generated file says %d", excluded, unassignedHereCount)
	}
}

func TestTheExclusionTableIsASortedSetOfSpans(t *testing.T) {
	if len(unassignedInUnicode14) == 0 {
		t.Fatal("no spans: the table was not generated, or the comparison produced nothing")
	}

	previous := -1

	for index, span := range unassignedInUnicode14 {
		switch {
		case span.first > span.last:
			t.Fatalf("span %d starts at U+%04X and ends at U+%04X", index, span.first, span.last)
		case span.first <= previous:
			t.Fatalf("span %d starts at U+%04X, which is not above the previous span's U+%04X", index, span.first, previous)
		case span.first < 0 || span.last > 0x10ffff:
			t.Fatalf("span %d names U+%04X..U+%04X, outside the code points either language has", index, span.first, span.last)
		}

		previous = span.last
	}
}

// TestPrintableRefusesShapesThatNameNoCodePoint holds the contract for the two values that are not code
// points. A negative code is what ScalarAt answers for a byte that spells none; a Python chr() of a value
// above U+10FFFF raises ValueError, so there is no character to call printable either way. Go's own
// unicode.IsPrint answers false for both without panicking - measured: IsPrint(-1) and IsPrint(0x110000)
// both answer false - so this refuses them explicitly rather than leaning on that behaviour.
func TestPrintableRefusesShapesThatNameNoCodePoint(t *testing.T) {
	for _, code := range []int{-1, -2, 0x110000, 0x110001, 0x7fffffff} {
		if Printable(code) {
			t.Errorf("code %d is not a code point and must not be called printable", code)
		}
	}
}
