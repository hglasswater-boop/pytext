package pytext

import "testing"

// The two rules these functions exist for were measured rather than reasoned out: an unpaired
// surrogate is ONE character of a Python str although it stands here as three octets, and a sequence
// that names no code point is passed over as one character rather than refused. The measurements are
// recorded in evidence/gb_probe_unit17b.txt (list() of such a text answers three items) and
// gb_probe_unit15_storeb.txt (the utf-8 encoder names position 1 of "\U0001f600\ud800").
//
// The overlong forms below (\xC0\x80, \xE0\x80\x80, \xF0\x80\x80\x80, and any other value written in
// more octets than its width allows) cannot arrive through a decoded Python JSON document: the
// reference's reader refuses raw bytes that are not valid UTF-8 before json.loads hands anything on,
// an overlong sequence among them (measured on a local CPython 3.12 - json.loads of b'"a\xe0\x80\x80b"'
// raises "'utf-8' codec can't decode byte 0xe0 in position 2: invalid continuation byte", while the
// "\ud800" escape still comes through as the one character these tests keep for it). They are held
// here anyway because ScalarAt is exported, and three packages now step through texts with it -
// internal/settings for its encoder positions, internal/catalog for repr, internal/webtask through
// Characters - so what that function says it answers must be what it answers: a value under the floor
// of its width is (-1, 1), like every other shape that spells no code point. Surrogates stay
// accepted, which is why both rules are tested side by side.

func TestCharactersOfATextAreItsPythonCharacters(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []string
	}{
		{
			name: "ordinary text splits at each octet",
			text: "abc",
			want: []string{"a", "b", "c"},
		},
		{
			name: "an empty text holds nothing",
			text: "",
			want: []string{},
		},
		{
			// The three octets internal/catalog keeps for U+D800: ED A0 80.
			name: "one unpaired surrogate is one item",
			text: "\xed\xa0\x80",
			want: []string{"\xed\xa0\x80"},
		},
		{
			name: "a text around one surrogate keeps three characters",
			text: "a\xed\xa0\x80b",
			want: []string{"a", "\xed\xa0\x80", "b"},
		},
		{
			name: "two surrogates are two characters, not six",
			text: "\xed\xa0\x80\xed\xb0\x80",
			want: []string{"\xed\xa0\x80", "\xed\xb0\x80"},
		},
		{
			name: "an astral character is one four-octet item",
			text: "\xf0\x9f\x98\x80",
			want: []string{"\xf0\x9f\x98\x80"},
		},
		{
			name: "a text mixing both counts as the reference counts it",
			text: "\xf0\x9f\x98\x80\xed\xa0\x80",
			want: []string{"\xf0\x9f\x98\x80", "\xed\xa0\x80"},
		},
		{
			name: "a NUL is a character of its own",
			text: "\x00a",
			want: []string{"\x00", "a"},
		},
		{
			name: "a stray continuation octet is one item and no code",
			text: "\xa0a",
			want: []string{"\xa0", "a"},
		},
		{
			// A sequence cut off mid-way holds no character, so each of its octets is passed over as
			// one item: a decoded text cannot hold these bytes, so the reference has no answer to
			// match here, and nothing invents one.
			name: "a truncated three-octet sequence is two items",
			text: "\xe3\x81",
			want: []string{"\xe3", "\x81"},
		},
		{
			// Overlong: U+0000 written in two octets. The 0xc0 lead names no sequence at all, so
			// both octets are taken one at a time, as any stray continuation octet is.
			name: "an overlong two-octet NUL is two items",
			text: "\xc0\x80",
			want: []string{"\xc0", "\x80"},
		},
		{
			// E0 80 80 spells U+0000 too: its continuation octets are well-formed and its lead is a
			// legal three-octet lead, so only the floor of the width (U+0800) tells it apart from
			// \xe0\xa0\x80, which stands as ONE item below.
			name: "an overlong three-octet NUL is three items, not one",
			text: "\xe0\x80\x80",
			want: []string{"\xe0", "\x80", "\x80"},
		},
		{
			// The last value that still fits in three octets, spelled in four: 0xFFFF under the
			// astral floor of U+10000.
			name: "an overlong four-octet BMP character is four items",
			text: "\xf0\x8f\xbf\xbf",
			want: []string{"\xf0", "\x8f", "\xbf", "\xbf"},
		},
		{
			// The same shape as the case above with text around it: an overlong sequence must not
			// swallow a real character standing next to it, since a caller walks by the width it answers.
			name: "text around an overlong four-octet NUL keeps its own characters",
			text: "a\xf0\x80\x80\x80b",
			want: []string{"a", "\xf0", "\x80", "\x80", "\x80", "b"},
		},
		{
			// Both rules at once, the pair that was wrong in opposite directions before: the
			// surrogate stays one item, the overlong beside it is taken one octet at a time.
			name: "a surrogate stays one item beside an overlong sequence",
			text: "\xed\xa0\x80\xe0\x80\x80\xed\xb0\x80",
			want: []string{"\xed\xa0\x80", "\xe0", "\x80", "\x80", "\xed\xb0\x80"},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			items := Characters(testCase.text)

			if len(items) != len(testCase.want) {
				t.Fatalf("answered %d items (%q), expected %d (%q)",
					len(items), items, len(testCase.want), testCase.want)
			}

			for position := range items {
				if items[position] != testCase.want[position] {
					t.Errorf("item %d is %q, expected %q", position, items[position],
						testCase.want[position])
				}
			}

			// Rejoining the items must give the text back exactly: nothing here re-encodes.
			joined := ""
			for _, item := range items {
				joined += item
			}

			if joined != testCase.text {
				t.Errorf("rejoining the items gave %q, expected the text as it was given (%q)",
					joined, testCase.text)
			}
		})
	}
}

func TestScalarAtNamesTheCodeOfEachCharacter(t *testing.T) {
	cases := []struct {
		name     string
		text     string
		wantCode int
		width    int
	}{
		{name: "an ASCII character", text: "a", wantCode: 0x61, width: 1},
		{name: "a two-octet character", text: "\xc3\xa9", wantCode: 0xe9, width: 2},
		{name: "an astral character", text: "\xf0\x9f\x98\x80", wantCode: 0x1f600, width: 4},
		{name: "the first surrogate of the block", text: "\xed\xa0\x80", wantCode: 0xd800, width: 3},
		{name: "the last surrogate of the block", text: "\xed\xbf\xbf", wantCode: 0xdfff, width: 3},
		{name: "a NUL", text: "\x00", wantCode: 0, width: 1},
		{name: "a stray continuation octet has no code", text: "\xa0", wantCode: -1, width: 1},
		{name: "a truncated sequence has no code and one octet", text: "\xe3\x81", wantCode: -1, width: 1},
		{name: "a five-octet lead has no code", text: "\xf5\x80\x80\x80", wantCode: -1, width: 1},
		{
			// Overlong forms: well-formed continuation octets under a legal lead, spelling a value
			// below what that width may write. Each is (-1, 1) with one octet taken, the same answer
			// the three lines above give, because no character stands at such an offset.
			name: "an overlong two-octet NUL has no code", text: "\xc0\x80", wantCode: -1, width: 1,
		},
		{
			name: "an overlong three-octet NUL has no code", text: "\xe0\x80\x80", wantCode: -1, width: 1,
		},
		{
			// U+07FF, the last character a TWO-octet sequence may write, spelled in three: E0 is a
			// legal lead and 9F BF are legal continuations, so nothing but the floor of the width
			// rejects this one.
			name: "an overlong three-octet U+07FF has no code", text: "\xe0\x9f\xbf", wantCode: -1, width: 1,
		},
		{
			// 0xFFFF, the last BMP character, spelled in four octets under the astral floor.
			name: "an overlong four-octet U+FFFF has no code", text: "\xf0\x8f\xbf\xbf", wantCode: -1, width: 1,
		},
		{
			name: "an overlong four-octet NUL has no code", text: "\xf0\x80\x80\x80", wantCode: -1, width: 1,
		},
		{
			// The floors themselves stay characters: rejecting an overlong form must not reject the
			// first value each width is allowed to spell, or every \u0080 and \u0800 in a real text
			// would be read as invalid bytes.
			name: "the least two-octet character is still one", text: "\xc2\x80", wantCode: 0x80, width: 2,
		},
		{
			name: "the least three-octet character is still one", text: "\xe0\xa0\x80", wantCode: 0x800, width: 3,
		},
		{
			name: "the least astral character is still one", text: "\xf0\x90\x80\x80", wantCode: 0x10000, width: 4,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			code, width := ScalarAt(testCase.text, 0)

			if code != testCase.wantCode || width != testCase.width {
				t.Errorf("answered code %#x over %d octets, expected %#x over %d",
					code, width, testCase.wantCode, testCase.width)
			}
		})
	}
}

// The same rule asked where it stands, at an offset inside a longer text, which is how every caller
// actually asks it: internal/settings counts characters to name a position in CPython's encoder
// message, internal/catalog writes repr by this step, and internal/webtask splits through Characters.
// Each caller moves on by the WIDTH answered here, so an overlong sequence that claimed three or four
// octets would hide the character standing in their wake rather than refuse its own.
func TestScalarAtRefusesAnOverlongSequenceAskedAtItsOffset(t *testing.T) {
	cases := []struct {
		name     string
		text     string
		index    int
		wantCode int
		width    int
	}{
		{
			name:     "an overlong after an ASCII character",
			text:     "a\xe0\x80\x80b",
			index:    1,
			wantCode: -1,
			width:    1,
		},
		{
			name:     "an overlong after a two-octet character",
			text:     "\xc3\xa9\xf0\x80\x80\x80",
			index:    2,
			wantCode: -1,
			width:    1,
		},
		{
			// The character right after a refused sequence is still named at its own octet: the
			// refusal may take one octet only.
			name:     "the astral floor after an overlong sequence",
			text:     "\xf0\x8f\xbf\xbf\xf0\x90\x80\x80",
			index:    4,
			wantCode: 0x10000,
			width:    4,
		},
		{
			// Both rules next to each other, in the order internal/settings walks them: the surrogate
			// at offset 0 keeps its code and its three octets, the overlong at offset 3 refuses and
			// takes one octet. No measured answer exists for the positions of such a text (the
			// reference never decodes it), so what this holds is only that the two rules do not reach
			// each other: accepting the overlong would drop the third octet of the walk's account,
			// refusing the surrogate would shift the one character the escape spells.
			name:     "a surrogate before an overlong sequence keeps its code",
			text:     "\xed\xa0\x80\xe0\x80\x80",
			index:    0,
			wantCode: 0xd800,
			width:    3,
		},
		{
			name:     "that overlong sequence refuses at its own offset",
			text:     "\xed\xa0\x80\xe0\x80\x80",
			index:    3,
			wantCode: -1,
			width:    1,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			code, width := ScalarAt(testCase.text, testCase.index)

			if code != testCase.wantCode || width != testCase.width {
				t.Errorf("answered code %#x over %d octets at offset %d, expected %#x over %d",
					code, width, testCase.index, testCase.wantCode, testCase.width)
			}
		})
	}
}

// Walking to the end of a text that holds both shapes: every real character is reached, in order, as
// one item of its own octets, and the refusals take one octet each so the walk ends where the text
// does rather than stepping over it.
func TestCharactersOfATextWithBothShapesKeepsEveryCharacter(t *testing.T) {
	text := "a\xc3\xa9\xe0\x80\x80\xf0\x90\x80\x80\xed\xa0\x80z"

	items := Characters(text)

	want := []string{"a", "\xc3\xa9", "\xe0", "\x80", "\x80", "\xf0\x90\x80\x80", "\xed\xa0\x80", "z"}

	if len(items) != len(want) {
		t.Fatalf("answered %d items (%q), expected %d (%q)", len(items), items, len(want), want)
	}

	for position := range items {
		if items[position] != want[position] {
			t.Errorf("item %d is %q, expected %q", position, items[position], want[position])
		}
	}

	covered := 0
	for _, item := range items {
		covered += len(item)
	}

	if covered != len(text) {
		t.Errorf("the items cover %d of the %d octets of the text", covered, len(text))
	}
}

// A position past the last octet asks nothing: every caller walks while its index is inside the text,
// and this holds that the walk of the longest text ends rather than reading out of it.
func TestCharactersOfTheLongestTextEndsWhereTheTextDoes(t *testing.T) {
	text := "a\xc3\xa9\xf0\x9f\x98\x80\xed\xa0\x80\xa0"

	items := Characters(text)

	if len(items) != 5 {
		t.Fatalf("answered %d items (%q), expected five", len(items), items)
	}

	used := 0
	for _, item := range items {
		used += len(item)
	}

	if used != len(text) {
		t.Errorf("the items cover %d of the %d octets of the text", used, len(text))
	}
}
