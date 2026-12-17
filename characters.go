package pytext

// Counting and splitting a text as a Python str does. Nothing here is Go's own iteration: a string
// that came from the application's readers can hold one character as three octets that name no code
// point (its catalog reader keeps an unpaired surrogate exactly that way, because Go's encoder
// refuses it), and utf8.DecodeRuneInString answers RuneError with a width of ONE for those bytes - so
// the ordinary range loop counts one character as three and names the wrong position in any message
// that counts positions.

// ScalarAt reads one character at an offset of a decoded text, as a Python str would count it: the
// code point and how many octets stand for it. An ED lead with two continuation octets is read as
// D800..DFFF, one character, which is what a Python str holds and what positions in CPython's own
// messages are counted in; an astral sequence gives one too (measured on the application's
// interpreter: "\U0001f600\ud800" names position 1 to the utf-8 encoder, evidence/
// gb_probe_unit15_storeb.txt, which is why internal/settings weighs its refusal with this).
//
// An OVERLONG sequence writes a value in more octets than its width allows: under U+0080 for two
// octets, under U+0800 for three, under U+10000 for four, so E0 80 80 spells U+0000 and F0 80 80 80
// spells it again. One character has one spelling in UTF-8, so such bytes name no character at all:
// they answer (-1, 1), one octet taken, exactly like every other invalid shape below. Go's own
// utf8.DecodeRuneInString takes one octet for them too, which is the width this answers.
//
// The surrogate halves are NOT refused by that rule, although a strict codec refuses their raw bytes
// ED A0 80 while decoding, exactly as it refuses the three overlong forms: a str holds the ONE
// character the \udXXX escape spells, and that escape is the form json.loads hands on. Positions in
// the messages above are counted in characters, so passing those octets over one by one would count
// three where the reference counts one: every position internal/settings reports after an unpaired
// surrogate would move, and internal/catalog's repr would write them as raw bytes instead of the one
// \udXXX escape it answers today.
//
// A code point of -1 means "no character here": a stray continuation octet, an overlong or
// out-of-range sequence, a truncated one. Such bytes cannot reach a caller that read a request body -
// the reference's codec refuses them while decoding, whose error handler accepts only the surrogate
// shape - so callers pass them over as one character each rather than inventing a refusal the
// reference never had.
func ScalarAt(text string, index int) (int, int) {
	lead := text[index]

	width := 0

	switch {
	case lead < 0x80:
		return int(lead), 1
	case lead >= 0xc2 && lead <= 0xdf:
		width = 2
	case lead >= 0xe0 && lead <= 0xef:
		width = 3
	case lead >= 0xf0 && lead <= 0xf4:
		width = 4
	default:
		return -1, 1
	}

	if index+width > len(text) || !continuesAt(index, width, text) {
		return -1, 1
	}

	code := int(lead&(0xff>>(width+1))) << (6 * (width - 1))
	for step := 1; step < width; step++ {
		code |= int(text[index+step]&0x3f) << (6 * (width - 1 - step))
	}

	if code > 0x10ffff {
		return -1, 1
	}

	// The floors of each width: anything under them says the same character a shorter sequence would.
	// A two-octet one cannot be crossed here, because the 0xc2 lead already demands U+0080 or more;
	// the three- and four-octet leads have no such guard, so E0 80 80 and F0 80 80 80 reach this line
	// with a code of zero, which an earlier version of this function handed back as a real character.
	if code < leastCodeAtWidth(width) {
		return -1, 1
	}

	return code, width
}

// leastCodeAtWidth is the first code point a sequence of that many octets may spell: U+0080 for two,
// U+0800 for three, U+10000 for four. Only those three widths reach this question - every other lead
// answers on its own line above - so any other width has no floor to cross and answers zero.
func leastCodeAtWidth(width int) int {
	switch width {
	case 2:
		return 0x80
	case 3:
		return 0x800
	case 4:
		return 0x10000
	default:
		return 0
	}
}

// continuesAt answers whether the octets after a lead are the continuation bytes that sequence needs.
func continuesAt(index, width int, text string) bool {
	for step := 1; step < width; step++ {
		if text[index+step] < 0x80 || text[index+step] > 0xbf {
			return false
		}
	}

	return true
}

// Characters is Python's list(text) over one text: an item per character, with the octets of each kept
// exactly as they stand. This is why it is not a range over the string: Go's own iteration substitutes
// U+FFFD for every byte sequence it cannot decode, and it calls the three octets of an unpaired
// surrogate exactly that (measured on this port - TestGoWritesASurrogateAsItsThreeOctets holds it in
// internal/catalog), so `list("a\ud800b")` would answer five replacement-shaped items where the
// reference answers three ('a', the surrogate, 'b' - measured on the application's interpreter,
// evidence/gb_probe_unit17b.txt). An astral character stays one four-octet item.
func Characters(text string) []string {
	items := make([]string, 0, len(text))

	for index := 0; index < len(text); {
		_, width := ScalarAt(text, index)

		items = append(items, text[index:index+width])

		index += width
	}

	return items
}
