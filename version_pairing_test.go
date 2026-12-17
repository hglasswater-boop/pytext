// The printability answer is a subtraction against one release of the Unicode tables, so the table and
// the build that reads it have to name the same release. This file asks that, because the failure
// otherwise looks like nothing at all: a build carrying different data would keep answering its own
// tables while every row here stayed internally consistent, and repr() would spell a character the
// reference escapes - which is a difference in the body of a real response, not a style question.
//
// What this does NOT claim: that a build with other Unicode data answers wrongly. It may well answer
// exactly as the reference does, and the measured rows in printable_test.go are what decides that. What
// is refused here is testing THIS table against data it was not computed from, because then "only the
// newer side lets something through" is no longer the property being checked.
package pytext

import (
	"runtime"
	"testing"
	"unicode"
)

func TestTheTableNamesTheUnicodeReleaseItWasSubtractedFrom(t *testing.T) {
	if generatedAgainstUnicodeVersion == "" {
		t.Fatal("the generated file names no Unicode release, so there is nothing to pair against")
	}

	if unicode.Version != generatedAgainstUnicodeVersion {
		t.Fatalf("this build's Unicode tables are %s while these spans were subtracted from %s; "+
			"re-run the comparison in pyprintable/README.md so the generator writes the table for the "+
			"data in use, or build with go %s, which is the toolchain that made this file",
			unicode.Version, generatedAgainstUnicodeVersion, generatedWithGoVersion)
	}

	if runtime.Version() != generatedWithGoVersion {
		t.Logf("these spans were written by %s and this test runs in %s; both carry Unicode %s, which is "+
			"what the answer depends on", generatedWithGoVersion, runtime.Version(), unicode.Version)
	}
}

// requiresMatchingUnicodeData stops a test whose expectation is what THIS toolchain's tables say. It is
// the same question as above, placed where the answer would otherwise be read from the wrong data.
func requiresMatchingUnicodeData(t *testing.T) {
	t.Helper()

	if unicode.Version != generatedAgainstUnicodeVersion {
		t.Skipf("this build carries Unicode %s and the table names %s: the subtraction may still be right, "+
			"but asking what this toolchain calls printable is not the question the table answers."+
			" Regenerate it (pyprintable/README.md) before reading this test again",
			unicode.Version, generatedAgainstUnicodeVersion)
	}
}
