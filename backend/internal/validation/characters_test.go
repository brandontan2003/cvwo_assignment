package validation

import "testing"

func TestHasEmoji(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"empty", "", false},
		{"plain text", "hello world", false},
		{"euro and degree symbols are not emoji", "€50 30°C", false},
		{"copyright sign is not emoji", "© Bran", false},
		{"non-Latin letters", "小明 नमस्ते José", false},
		{"grinning face", "a😀", true},
		{"thumbs up with skin tone", "👍🏽", true},
		{"red heart with variation selector", "❤\uFE0F", true},
		{"bare variation selector", "a\uFE0F", true},
		{"keycap combining mark", "1\u20E3", true},
		{"flag", "🇸🇬", true},
		{"star", "⭐", true},
		{"watch", "\u231A", true},
		{"hourglass", "\u231B", true},
		{"start of media buttons", "\u23E9", true},
		{"end of clocks", "\u23F3", true},
		{"start of miscellaneous symbols", "\u2600", true},
		{"end of dingbats", "\u27BF", true},
		{"small square", "\u25FD", true},
		{"large square", "\u2B1B", true},
		{"circle", "\u2B55", true},
		{"start of newer emoji block", "\U0001F000", true},
		{"end of newer emoji block", "\U0001FAFF", true},
		{"just past the newer emoji block", "\U0001FB00", false},
		{"just before the star range", "\u2B4F", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := HasEmoji(tc.input); got != tc.want {
				t.Fatalf("HasEmoji(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

func TestHasNullByte(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"empty", "", false},
		{"plain text", "abc", false},
		{"other control characters", "a\n\tb", false},
		{"only a null byte", "\x00", true},
		{"null byte in the middle", "a\x00b", true},
		{"null byte at the end", "abc\x00", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := HasNullByte(tc.input); got != tc.want {
				t.Fatalf("HasNullByte(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

func TestIsAllowedName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"empty passes", "", true},
		{"plain space passes", " ", true},
		{"words with spaces", "brandon t", true},
		{"accents", "José", true},
		{"Chinese", "小明", true},
		{"Devanagari with combining marks", "नमस्ते", true},
		{"apostrophe and hyphen", "O'Brien-Tan", true},
		{"euro sign", "€50", true},
		{"degree sign", "30°C", true},
		{"copyright sign", "© Bran", true},
		{"emoji fails", "a😀", false},
		{"null byte fails", "a\x00", false},
		{"newline fails", "a\nb", false},
		{"tab fails", "a\tb", false},
		{"carriage return fails", "a\rb", false},
		{"delete character fails", "a\x7Fb", false},
		{"zero-width space fails", "a\u200Bb", false},
		{"zero-width joiner fails", "a\u200Db", false},
		{"byte order mark fails", "a\uFEFFb", false},
		{"text-direction override fails", "a\u202Eb", false},
		{"no-break space fails", "a\u00A0b", false},
		{"ideographic space fails", "a\u3000b", false},
		{"hangul filler fails", "a\u3164b", false},
		{"braille blank fails", "a\u2800b", false},
		{"musical null notehead fails", "a\U0001D159b", false},
		{"egyptian blank 13441 fails", "a\U00013441b", false},
		{"egyptian blank 13442 fails", "a\U00013442b", false},
		{"khitan filler fails", "a\U00016FE4b", false},
		{"variation selector fails", "a\uFE0Eb", false},
		{"unassigned code point fails", "a\u0378b", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := isAllowedName(tc.input); got != tc.want {
				t.Fatalf("isAllowedName(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}
