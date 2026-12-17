// The integer reading of CPython's int(): which blanks it skips before looking at digits, how Unicode
// decimal digits reach ASCII, and what shapes it refuses. See doc.go for what this package is.

package pytext

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// DecimalDigits maps Unicode Nd digits to ASCII and preserves other runes.
// Python's int/float and \d regular expressions use these decimal values.
func DecimalDigits(text string) string {
	var out strings.Builder
	for _, r := range text {
		mapped := false
		if r <= 0xffff {
			for _, entry := range unicode.Nd.R16 {
				n := uint32(r)
				lo, hi, stride := uint32(entry.Lo), uint32(entry.Hi), uint32(entry.Stride)
				if n >= lo && n <= hi && (n-lo)%stride == 0 {
					out.WriteByte('0' + byte((n-lo)/stride%10))
					mapped = true
					break
				}
			}
		} else {
			for _, entry := range unicode.Nd.R32 {
				n := uint32(r)
				if n >= entry.Lo && n <= entry.Hi && (n-entry.Lo)%entry.Stride == 0 {
					out.WriteByte('0' + byte((n-entry.Lo)/entry.Stride%10))
					mapped = true
					break
				}
			}
		}
		if !mapped {
			out.WriteRune(r)
		}
	}
	return out.String()
}

// TrimNumeric removes the blanks int()/float() skip when converting text.
// That set is *not* str.strip()'s: CPython hands digits parsing only ASCII
// spaces and the characters str.strip() also drops, except U+001C-U+001F
// (information separators, category Cc), so `int("\x1c1")` raises ValueError
// while `"\x1c1".strip()` alone would have produced "1" (measured on CPython
// 3.12.10 Windows and 3.12.3 Linux gate hosts). Go's unicode.IsSpace answers
// true for exactly Python's numeric blanks - it excludes those four separators,
// the zero-width characters and the BOM, and includes NEL, NBSP, the Ogham
// space and every Zs/Zl/Zp separator - so no extra clause is needed here.
func TrimNumeric(text string) string {
	return strings.TrimFunc(text, unicode.IsSpace)
}

var integerPattern = regexp.MustCompile(`^[+-]?[0-9](?:_?[0-9])*$`)

// IntegerText normalizes text exactly as int()/float() would read it: the
// numeric blanks above, then Unicode decimal digits mapped to ASCII.
func IntegerText(text string) (string, error) {
	text = TrimNumeric(text)
	text = DecimalDigits(text)
	if !integerPattern.MatchString(text) {
		return "", errors.New("invalid integer")
	}
	return strings.ReplaceAll(text, "_", ""), nil
}
func ParseInt(text string) (int64, error) {
	text, err := IntegerText(text)
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(text, 10, 64)
}
func ParseUint(text string) (uint64, error) {
	text, err := IntegerText(text)
	if err != nil {
		return 0, err
	}
	return strconv.ParseUint(strings.TrimPrefix(text, "+"), 10, 64)
}
