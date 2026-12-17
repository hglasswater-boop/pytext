package pytext

// Printability, for the three places in this repository that spell a string the way CPython's repr()
// does: internal/catalog/manifest.go pyStringRepr, internal/preview/pysem.go's repr through
// isPythonUnprintable, and internal/webhttp/pyint.go pyRepr. Each of them escapes a character when Python
// would escape it, which means the predicate they ask has to be the one the application's interpreter
// answers - not merely a predicate that agrees on the characters anyone happened to try.
//
// The rule is shared. Measured over all 1,114,112 code points, Go's unicode.IsPrint is exactly "not in
// Cc, Cf, Cs, Co, Cn, Zl, Zp, Zs - except U+0020" applied to the UnicodeData release Go was built with,
// and CPython's str.isprintable() is the same rule over the release its own build carries, each with no
// difference at all (pyprintable/README.md holds how that was checked). So nothing of the rule
// needs porting here.
//
// What differs is the DATA. This toolchain (go1.27.4) declares unicode.Version 17.0.0; the interpreter
// the application runs under, /mnt/d/code/github_backup/.venv/Scripts/python.exe, is CPython 3.11.9 and
// reports unicodedata.unidata_version 14.0.0. Over those two, Go calls 15,097 code points in 110 spans
// printable that the reference does not - every one of them a character assigned after 14.0, which that
// interpreter still counts as unassigned, and str.isprintable() of an unassigned character is false -
// while there is nothing the other way: no character the reference escapes would this tree leave
// literal. The consequence is a spelling, and it is observable: str() of a decoded value reaches the body
// of a real 409 answer (web.py :837 spells an operation id through it), so a title or path holding
// U+1FAE8 would be written raw here while the reference writes \U0001fae8.
//
// So Printable asks Go's tables and then subtracts the points the reference does not have. A character
// both sides know answers as it did before: U+00A0, U+200B and U+0085 stay unprintable in this predicate
// exactly as they do in Go's, and U+FE0F stays literal, because the subtraction removes only characters
// newer than the reference and none of those is among them - the package test names each case. When this
// toolchain is upgraded, regenerate the table with the commands in pyprintable/README.md and let
// that test say whether the boundary moved.

import "unicode"

// codePointRun is one span of code points, both ends included.
type codePointRun struct {
	first int
	last  int
}

// Printable answers whether the application's interpreter would write a code point literally inside a
// repr() - the sense of CPython's str.isprintable(), which is false for every character classed Other
// (Cc, Cf, Cs, Co, Cn) or Separator (Zs, Zl, Zp) except U+0020 itself.
//
// The argument is an int rather than a rune because that is what pytext.ScalarAt answers for a position
// in a string: a code above the BMP comes back as a number, and so does -1, the shape that names no
// character at all. A code point outside U+0000..U+10FFFF is not a character in either language
// (Python's chr() raises ValueError there), and Go's unicode.IsPrint answers false for a negative value
// and for one past the end without panicking (measured: IsPrint(-1) and IsPrint(0x110000) both answer
// false), so this answers false for those too rather than reaching a table they do not name.
func Printable(code int) bool {
	if code < 0 || code > 0x10ffff {
		return false
	}

	if occupies(unassignedInUnicode14, code) {
		return false
	}

	return unicode.IsPrint(rune(code))
}

// occupies answers whether a sorted, non-overlapping table holds one code point. pytext's own test
// refuses such a table before it trusts it, so this may binary-search it; the table is small enough
// that the search is a handful of comparisons, which matters because a repr() calls this per character.
func occupies(spans []codePointRun, code int) bool {
	low := 0
	high := len(spans)

	for low < high {
		middle := low + (high-low)/2

		switch {
		case code < spans[middle].first:
			high = middle
		case code > spans[middle].last:
			low = middle + 1
		default:
			return true
		}
	}

	return false
}
