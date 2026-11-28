package srt

import (
	"unicode/utf16"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

func decodeUTF16LE(b []byte) string { return decodeUTF16(b, true) }
func decodeUTF16BE(b []byte) string { return decodeUTF16(b, false) }

func decodeUTF16(b []byte, littleEndian bool) string {
	if len(b) < 2 {
		return ""
	}
	u16 := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		if littleEndian {
			u16 = append(u16, uint16(b[i])|uint16(b[i+1])<<8)
		} else {
			u16 = append(u16, uint16(b[i])<<8|uint16(b[i+1]))
		}
	}
	return string(utf16.Decode(u16))
}

// decodeGBK converts GBK/GB18030 bytes to UTF-8. Invalid bytes are replaced
// with the Unicode replacement character by the decoder rather than aborting.
func decodeGBK(b []byte) string {
	out, _, _ := transform.Bytes(simplifiedchinese.GB18030.NewDecoder(), b)
	return string(out)
}
