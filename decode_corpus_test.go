// The decode corpus is CPython's own answers, measured on the application's interpreter
// (evidence/gb_probe_pytext_decode.txt: "interpreter 3.11.9 ucd 14.0.0", one case per line as
// input-hex|expected-utf8-hex). It exists because errors="replace" is what every percent decoder
// below WSGI uses when it turns escaped bytes into text, and because the interesting part of that
// rule - what a byte sequence that spells nothing becomes - is NOT visible in any application
// fixture: web-http.json carries "%FF" and a truncated escape, which is where the port was first
// checked. So this file asks the whole shape space rather than the parts a request happened to use.
package pytext

import (
	"bufio"
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDecodingByteSequencesAnswersWhatTheReferenceAnswered(t *testing.T) {
	cases := readDecodeCorpus(t, "evidence/gb_probe_pytext_decode.txt")

	var failures []string
	for _, one := range cases {
		if got := ReplaceInvalidUTF8(one.input); got != one.want {
			if len(failures) < 12 {
				failures = append(failures, "bytes "+one.rawInput+" became "+
					hexOf(got)+", the reference answered "+hexOf(one.want))
			}
		}
	}

	if len(failures) != 0 {
		t.Errorf("ReplaceInvalidUTF8 differs from CPython on %d of %d measured sequences:\n  %s",
			len(failures), len(cases), strings.Join(failures, "\n  "))
	}
}

// TestDecodingValidTextIsUntouched is the other half of the same corpus: every sequence that IS
// valid UTF-8 must come back as it was given, since a decoder that reshapes valid text would
// change paths and payloads that already spell characters.
func TestDecodingValidTextIsUntouched(t *testing.T) {
	cases := readDecodeCorpus(t, "evidence/gb_probe_pytext_decode.txt")

	rewritten := 0
	for _, one := range cases {
		raw := one.input
		if !utf8.ValidString(raw) {
			continue
		}

		if got := ReplaceInvalidUTF8(raw); got != raw {
			t.Errorf("valid bytes %s were rewritten to %s", one.rawInput, hexOf(got))
		}

		rewritten++
	}

	if rewritten == 0 {
		t.Fatal("the corpus holds no valid sequence, so nothing asked whether valid text is left alone")
	}

	t.Logf("%d of %d corpus rows are valid UTF-8 and were returned unchanged", rewritten, len(cases))
}

type decodeCase struct {
	rawInput string
	input    string
	rawWant  string
	want     string
}

func readDecodeCorpus(t *testing.T, path string) []decodeCase {
	t.Helper()

	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("the measured corpus could not be opened: %v", err)
	}

	defer file.Close()

	var cases []decodeCase

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		rawInput, rawWant, found := strings.Cut(line, "|")
		if !found {
			t.Fatalf("corpus line %q is not input|expected", line)
		}

		input, err := decodeHex(rawInput)
		if err != nil {
			t.Fatalf("corpus input %q: %v", rawInput, err)
		}

		want, err := decodeHex(rawWant)
		if err != nil {
			t.Fatalf("corpus answer %q: %v", rawWant, err)
		}

		cases = append(cases, decodeCase{rawInput: rawInput, input: input, rawWant: rawWant, want: want})
	}

	if err := scanner.Err(); err != nil {
		t.Fatalf("reading the corpus failed: %v", err)
	}

	if len(cases) < 1000 {
		t.Fatalf("the corpus holds only %d cases; it was replaced with something smaller", len(cases))
	}

	return cases
}

func decodeHex(text string) (string, error) {
	if len(text)%2 != 0 {
		return "", os.ErrInvalid
	}

	bytesOut := make([]byte, len(text)/2)

	for index := 0; index < len(text); index += 2 {
		value, err := hexPair(text[index], text[index+1])
		if err != nil {
			return "", err
		}

		bytesOut[index/2] = value
	}

	return string(bytesOut), nil
}

func hexPair(high, low byte) (byte, error) {
	value := 0

	for _, pair := range []byte{high, low} {
		switch {
		case pair >= '0' && pair <= '9':
			value = value*16 + int(pair-'0')
		case pair >= 'a' && pair <= 'f':
			value = value*16 + int(pair-'a'+10)
		default:
			return 0, os.ErrInvalid
		}
	}

	return byte(value), nil
}

func hexOf(text string) string {
	const digits = "0123456789abcdef"

	out := make([]byte, 0, len(text)*2)
	for _, value := range []byte(text) {
		out = append(out, digits[value>>4], digits[value&0x0f])
	}

	return string(out)
}
