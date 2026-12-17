package pytext

import "errors"

var ErrBase64NonASCII = errors.New("base64: non-ASCII metadata")
var ErrBase64Padding = errors.New("base64: incorrect padding")

// DecodeBase64 matches base64.b64decode(str, validate=False), including permissive padding.
func DecodeBase64(text string) ([]byte, error) {
	// b64decode(str) ASCII-encodes the entire argument before it processes
	// padding, including any otherwise ignored suffix.
	for _, r := range text {
		if r > 127 {
			return nil, ErrBase64NonASCII
		}
	}
	result := []byte{}
	var quartet [4]byte
	count, padding := 0, 0
	for _, r := range text {
		if r > 127 {
			return nil, ErrBase64NonASCII
		}
		if r == '=' {
			if count >= 2 {
				padding++
				if count+padding >= 4 {
					result = append(result, quartet[0]<<2|quartet[1]>>4)
					if count == 3 {
						result = append(result, quartet[1]<<4|quartet[2]>>2)
					}
					return result, nil
				}
			}
			continue
		}
		var value byte
		switch {
		case r >= 'A' && r <= 'Z':
			value = byte(r - 'A')
		case r >= 'a' && r <= 'z':
			value = byte(r - 'a' + 26)
		case r >= '0' && r <= '9':
			value = byte(r - '0' + 52)
		case r == '+':
			value = 62
		case r == '/':
			value = 63
		default:
			continue
		}
		padding = 0
		quartet[count] = value
		count++
		if count == 4 {
			result = append(result, quartet[0]<<2|quartet[1]>>4, quartet[1]<<4|quartet[2]>>2, quartet[2]<<6|quartet[3])
			count = 0
		}
	}
	if count != 0 {
		return nil, ErrBase64Padding
	}
	return result, nil
}
