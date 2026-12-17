package pytext

import (
	"strings"
	"unicode/utf8"
)

// ReplaceInvalidUTF8 reads bytes as text the way Python's str(bytes, "utf-8",
// errors="replace") does, which is what unquote(), url_decode() and WSGI itself
// use whenever they turn escaped or raw bytes into text: each invalid maximal
// subsequence becomes one U+FFFD, and an incomplete sequence at the end counts
// as one too rather than once per byte.
//
// Two ports of the same rule are measured: internal/engineio's percent decoder
// against engine-io.json (a client sending malformed bytes in a payload), and
// internal/webhttp's path decoder against web-http.json ("an escape that no
// UTF-8 text spells becomes the replacement character in a path": %FF became
// EF BF BD, the UTF-8 spelling of one replacement character, and the truncated
// "%E3%81" also became exactly one). Valid input is returned as it was given,
// so this never changes text that already decodes.
func ReplaceInvalidUTF8(text string) string {
	if utf8.ValidString(text) {
		return text
	}

	var out strings.Builder

	for len(text) != 0 {
		character, width := utf8.DecodeRuneInString(text)
		if character != utf8.RuneError || width != 1 {
			out.WriteString(text[:width])
			text = text[width:]

			continue
		}

		width = 1
		for width < len(text) && width < utf8.UTFMax &&
			!utf8.FullRuneInString(text[:width+1]) {
			width++
		}

		out.WriteRune(utf8.RuneError)
		text = text[width:]
	}

	return out.String()
}
