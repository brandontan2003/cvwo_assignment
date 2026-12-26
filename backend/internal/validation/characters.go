package validation

import (
	"strings"
	"unicode"
)

// emoji lists the characters that show as emoji by default.
var emoji = &unicode.RangeTable{
	R16: []unicode.Range16{
		{0x20E3, 0x20E3, 1}, // keycap, as in 1️⃣
		{0x231A, 0x231B, 1}, // watch, hourglass
		{0x23E9, 0x23F3, 1}, // media buttons, clocks
		{0x25FD, 0x25FE, 1}, // small squares
		{0x2600, 0x27BF, 1}, // miscellaneous symbols and dingbats
		{0x2B1B, 0x2B1C, 1}, // large squares
		{0x2B50, 0x2B55, 1}, // star, circle
		{0xFE0F, 0xFE0F, 1}, // turns the character before it into an emoji
	},
	R32: []unicode.Range32{{0x1F000, 0x1FAFF, 1}}, // all newer emoji, flags and skin tones
}

// blank lists the characters that count as printable but show nothing.
var blank = &unicode.RangeTable{
	R16: []unicode.Range16{{0x2800, 0x2800, 1}}, // Braille blank
	R32: []unicode.Range32{
		{0x13441, 0x13442, 1}, // Egyptian blanks
		{0x16FE4, 0x16FE4, 1}, // Khitan filler
		{0x1D159, 0x1D159, 1}, // musical null notehead
	},
}

func isVisible(r rune) bool {
	return unicode.IsPrint(r) && r != ' ' &&
		!unicode.In(r, blank, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

// HasEmoji reports whether any character in s shows as an emoji.
func HasEmoji(s string) bool {
	for _, r := range s {
		if unicode.Is(emoji, r) {
			return true
		}
	}
	return false
}

// HasNullByte reports whether s contains a null byte, which Postgres can't store.
func HasNullByte(s string) bool {
	return strings.ContainsRune(s, 0)
}

// isAllowedName reports whether s has no emoji and only visible characters or
// plain spaces. The empty string passes.
func isAllowedName(s string) bool {
	if HasEmoji(s) {
		return false
	}
	for _, r := range s {
		if r != ' ' && !isVisible(r) {
			return false
		}
	}
	return true
}
