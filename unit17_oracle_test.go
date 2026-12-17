// Independent regression oracles; see ../README.md in the isolated handover.
// No lookup of the table under test is used to calculate the expected digest.
package pytext

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestUnit17ReferencePrintableDigest(t *testing.T) {
	const want = "8a3c3a3d69c6e08239dab306dcf53a58ec670792bac351388902bb0a4c818343"
	bitmap := make([]byte, 0x110000)
	for cp := range bitmap {
		if Printable(cp) {
			bitmap[cp] = 1
		}
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(bitmap)); got != want {
		t.Fatalf("UCD 14 printable oracle: got %s, want %s", got, want)
	}
}

func TestUnit17ScalarAllOverlongEncodings(t *testing.T) {
	tested := 0
	for _, row := range []struct{ width, floor, lead int }{{2, 0x80, 0xc0}, {3, 0x800, 0xe0}, {4, 0x10000, 0xf0}} {
		for n := 0; n < row.floor; n++ {
			var raw [4]byte
			v := n
			for j := row.width - 1; j > 0; j-- {
				raw[j] = 0x80 | byte(v&63)
				v >>= 6
			}
			raw[0] = byte(row.lead | v)
			s := "a" + string(raw[:row.width]) + "b"
			if got, width := ScalarAt(s, 1); got != -1 || width != 1 {
				t.Fatalf("overlong %x returned %d/%d", raw[:row.width], got, width)
			}
			tested++
		}
	}
	t.Logf("checked %d overlong forms at nonzero offset", tested)
}

func TestUnit17ScalarAllSurrogateHalves(t *testing.T) {
	for cp := 0xd800; cp <= 0xdfff; cp++ {
		s := string([]byte{0xed, 0x80 | byte((cp>>6)&63), 0x80 | byte(cp&63)})
		if got, width := ScalarAt(s, 0); got != cp || width != 3 {
			t.Fatalf("U+%04X returned %d/%d", cp, got, width)
		}
	}
}
