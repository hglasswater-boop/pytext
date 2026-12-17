// The reference vectors, measured on the application's interpreter (evidence/
// gb_probe_pytext_extract.txt, first line "interpreter|3.11.9|14.0.0"). Each row is one call with its
// input escaped as \uXXXX and either an answer or the exception type Python raised. This is what makes
// the package verifiable by itself: nothing here reaches into a consumer, so the same file can be read
// again after any change to see whether a conversion moved away from CPython.
//
// What is asserted and what is not, per kind:
//   - "int" is this package's IntegerText and ParseInt. Python's answer is a value of unlimited size;
//     these rows hold values that fit in int64, which is the range the callers ask for. An arbitrary
//     precision case is not tested here: webhttp owns the digit-limit refusal (4300) and its spelling,
//     and that stays where the measured messages are.
//   - "b64decode" is DecodeBase64. A refusal is compared as a refusal: the port names its own two
//     errors, so it does not reproduce binascii's sentences, and no caller prints them.
//   - "utf8replace" is ReplaceInvalidUTF8, checked against the whole shape space in
//     gb_probe_pytext_decode.txt rather than the few cases in this file.
//   - "isdigit" and "strip" are kept as context only, NOT asserted. They are what str.isdigit and
//     str.strip answer, and str.strip strips four characters that int() refuses (\x1C-\x1F), which is
//     exactly why TrimNumeric follows numeric blanks instead of str.strip (see TrimNumeric's comment).
//     Asserting those rows would pin this package to the wrong rule.
package pytext

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestReadingAnIntegerAnswersWhatTheReferenceAnswered(t *testing.T) {
	rows := readVectorRows(t, "evidence/gb_probe_pytext_extract.txt", "int")

	if len(rows) < 20 {
		t.Fatalf("only %d int rows were read; the vectors were replaced with something smaller", len(rows))
	}

	accepted := 0
	refused := 0

	for _, row := range rows {
		if row.raised != "" {
			if value, err := ParseInt(row.input); err == nil {
				t.Errorf("int(%s): the reference raised %s, this answered %d", row.escapedInput,
					row.raised, value)
			}

			refused++

			continue
		}

		want, err := strconv.ParseInt(row.answer, 10, 64)
		if err != nil {
			t.Fatalf("int(%s): the recorded answer %q is not an int64: %v", row.escapedInput, row.answer, err)
		}

		normalized, normErr := IntegerText(row.input)
		if normErr != nil {
			t.Errorf("int(%s): the reference answered %d, this refused the text as %v", row.escapedInput,
				want, normErr)

			continue
		}

		// The normalized text must be a plain decimal spelling of the same number: that is what every
		// caller passes on to strconv, and what the reference's own int() produced from Unicode digits.
		if again, err := strconv.ParseInt(normalized, 10, 64); err != nil || again != want {
			t.Errorf("int(%s): normalization produced %q, which does not spell %d (%v)", row.escapedInput,
				normalized, want, err)

			continue
		}

		value, parseErr := ParseInt(row.input)
		if parseErr != nil {
			t.Errorf("int(%s): the reference answered %d, this refused: %v", row.escapedInput, want, parseErr)

			continue
		}

		if value != want {
			t.Errorf("int(%s): the reference answered %d, this answered %d", row.escapedInput, want, value)

			continue
		}

		accepted++
	}

	if accepted == 0 || refused == 0 {
		t.Fatalf("the int rows covered only one side (%d accepted, %d refused)", accepted, refused)
	}

	t.Logf("%d accepted and %d refused, matching CPython on every row", accepted, refused)
}

func TestDecodingBase64AnswersWhatTheReferenceAnswered(t *testing.T) {
	rows := readVectorRows(t, "evidence/gb_probe_pytext_extract.txt", "b64decode")

	if len(rows) < 8 {
		t.Fatalf("only %d b64decode rows were read", len(rows))
	}

	accepted := 0
	refused := 0

	for _, row := range rows {
		if row.raised != "" {
			if _, err := DecodeBase64(row.input); err == nil {
				t.Errorf("b64decode(%s): the reference raised %s, this answered", row.escapedInput, row.raised)
			}

			refused++

			continue
		}

		want, err := decodeBytesRepr(row.answer)
		if err != nil {
			t.Fatalf("b64decode(%s): the recorded answer %q could not be read: %v", row.escapedInput,
				row.answer, err)
		}

		got, decodeErr := DecodeBase64(row.input)
		if decodeErr != nil {
			t.Errorf("b64decode(%s): the reference answered %q, this refused: %v", row.escapedInput, want,
				decodeErr)

			continue
		}

		if string(got) != want {
			t.Errorf("b64decode(%s): the reference answered %q, this answered %q", row.escapedInput, want,
				string(got))

			continue
		}

		accepted++
	}

	if accepted == 0 || refused == 0 {
		t.Fatalf("the b64decode rows covered only one side (%d accepted, %d refused)", accepted, refused)
	}

	t.Logf("%d decoded to the same octets and %d refused, matching CPython on every row", accepted, refused)
}

// TestTheRecordedPrintableCountIsTheOneThisPackageAnswers is the same measurement another reader
// made on their own (evidence/dot-unit17-independent-4511890/README.md): one byte per code point over
// all of U+0000..U+10FFFF, in ascending order, SHA-256'd. The interpreter's own line in the vectors
// file says 144,516, and unit17_oracle_test.go holds that digest too - this row asks for the COUNT,
// which is the number a maintainer can compare against `python -c "print(sum(...))"` without a table.
func TestTheRecordedPrintableCountIsTheOneThisPackageAnswers(t *testing.T) {
	const want = 144_516

	count := 0
	for code := 0; code < 0x110000; code++ {
		if Printable(code) {
			count++
		}
	}

	if count != want {
		t.Errorf("this package calls %d code points printable, the reference interpreter answered %d",
			count, want)
	}

	row := findRow(t, "printable_digest")
	if row.input != strconv.Itoa(want) {
		t.Errorf("the vectors file records %s printable code points, expected %d", row.input, want)
	}

	// The digest on that line is the one TestUnit17ReferencePrintableDigest pins, so a regenerated
	// vectors file that disagrees with the table would show up here as well as there.
	const wantDigest = "8a3c3a3d69c6e08239dab306dcf53a58ec670792bac351388902bb0a4c818343"
	if row.answer != wantDigest {
		t.Errorf("the vectors file records digest %s, this package pins %s", row.answer, wantDigest)
	}
}

type vectorRow struct {
	name         string
	escapedInput string
	input        string
	raised       string
	answer       string
}

func readVectorRows(t *testing.T, path, name string) []vectorRow {
	t.Helper()

	all := readVectorFile(t, path)

	var rows []vectorRow
	for _, row := range all {
		if row.name == name {
			rows = append(rows, row)
		}
	}

	return rows
}

func findRow(t *testing.T, name string) vectorRow {
	t.Helper()

	for _, row := range readVectorFile(t, "evidence/gb_probe_pytext_extract.txt") {
		if row.name == name {
			return row
		}
	}

	t.Fatalf("no row named %q in the vectors file", name)

	return vectorRow{}
}

func readVectorFile(t *testing.T, path string) []vectorRow {
	t.Helper()

	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the vectors could not be read: %v", err)
	}

	var rows []vectorRow

	for _, line := range strings.Split(string(text), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.Split(line, "|")
		if len(parts) != 4 {
			t.Fatalf("vector line %q is not name|input|answer-or-type|value", line)
		}

		row := vectorRow{name: parts[0], escapedInput: parts[1]}

		input, err := unescape(parts[1])
		if err != nil {
			t.Fatalf("vector input %q: %v", parts[1], err)
		}

		row.input = input

		if parts[2] != "ok" {
			row.raised = parts[2]
		}

		row.answer = parts[3]

		rows = append(rows, row)
	}

	if len(rows) == 0 {
		t.Fatalf("%s holds no measured rows", path)
	}

	return rows
}

// unescape reads the two forms the probe writes: \uXXXX for anything up to U+FFFF and \UXXXXXXXX
// above it, which is how a str with an astral character reaches this file. Nothing else appears in
// its input column, so a backslash that is neither form is a damaged file rather than a value.
func unescape(text string) (string, error) {
	var out strings.Builder

	for index := 0; index < len(text); {
		if text[index] != '\\' {
			out.WriteByte(text[index])
			index++

			continue
		}

		if index+1 >= len(text) {
			return "", strconv.ErrSyntax
		}

		width := 0

		switch {
		case text[index+1] == 'u':
			width = 4
		case text[index+1] == 'U':
			width = 8
		default:
			return "", strconv.ErrSyntax
		}

		if len(text)-index < 2+width {
			return "", strconv.ErrSyntax
		}

		value, err := strconv.ParseUint(text[index+2:index+2+width], 16, 32)
		if err != nil {
			return "", err
		}

		out.WriteRune(rune(value))
		index += 2 + width

		continue
	}

	return out.String(), nil
}

// decodeBytesRepr reads the b'...' form Python's repr writes: plain ASCII octets and \xNN escapes.
// The quote forms repr uses for a bytes value containing a single quote were not needed by these
// rows, so one that shows up here is an error rather than a guess.
func decodeBytesRepr(repr string) (string, error) {
	if !strings.HasPrefix(repr, "b'") || !strings.HasSuffix(repr, "'") {
		return "", strconv.ErrSyntax
	}

	body := repr[2 : len(repr)-1]

	var out strings.Builder

	for index := 0; index < len(body); {
		if body[index] != '\\' {
			out.WriteByte(body[index])
			index++

			continue
		}

		if len(body)-index >= 4 && body[index+1] == 'x' {
			value, err := strconv.ParseUint(body[index+2:index+4], 16, 8)
			if err != nil {
				return "", err
			}

			out.WriteByte(byte(value))
			index += 4

			continue
		}

		return "", strconv.ErrSyntax
	}

	return out.String(), nil
}
