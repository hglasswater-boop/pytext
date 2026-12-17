// goscan answers what this Go tree considers printable, over every code point it can name.
//
//	goscan bitmap          a hex bitmap, 1 bit per code point (LSB first within each byte), wrapped at
//	                       200 hex characters per line; the number of set bits goes to stderr so that
//	                       pyprintable/compare can check the file it was given is whole
//	goscan version         unicode.Version and the Go toolchain, the two facts a reader of the table
//	                       needs in order to know which side of the comparison it describes
//
// The rule is not reimplemented here: this writes exactly what unicode.IsPrint answers, because that is
// the predicate every repr() in this repository asked until the difference below was measured. What the
// application's interpreter answers instead comes from ../pyscan/scan_printability.py, run on THAT
// interpreter - see the README.
package main

import (
	"encoding/hex"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"unicode"
)

const max = 0x110000

func main() {
	mode := "bitmap"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}

	switch mode {
	case "version":
		fmt.Printf("unicode.Version=%s go=%s\n", unicode.Version, runtime.Version())
	case "bitmap":
		bits := make([]byte, max/8)

		set := 0

		for code := 0; code < max; code++ {
			if unicode.IsPrint(rune(code)) {
				bits[code>>3] |= 1 << uint(code&7)

				set++
			}
		}

		text := hex.EncodeToString(bits)

		for index := 0; index < len(text); index += 200 {
			end := index + 200
			if end > len(text) {
				end = len(text)
			}

			fmt.Println(text[index:end])
		}

		fmt.Fprintf(os.Stderr, "TRUE %d BYTES %d\n", set, len(bits))
	case "probe":
		fmt.Printf("unicode.Version=%s go=%s\n", unicode.Version, runtime.Version())

		for _, name := range os.Args[2:] {
			code := parseCodePoint(name)

			fmt.Printf("cp=U+%04X IsPrint=%v\n", code, unicode.IsPrint(code))
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown mode %q (want bitmap, version or probe)\n", mode)
		os.Exit(2)
	}
}

// parseCodePoint takes U+1FAE8 or 1fae8; the prefix is optional because a shell tends to eat it.
func parseCodePoint(text string) rune {
	trimmed := strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(text)), "U+")

	value, err := strconv.ParseInt(trimmed, 16, 32)
	if err != nil {
		fmt.Fprintf(os.Stderr, "not a code point: %q\n", text)
		os.Exit(2)
	}

	return rune(value)
}
