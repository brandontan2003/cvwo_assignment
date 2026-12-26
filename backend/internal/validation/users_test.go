package validation

import (
	"strings"
	"testing"
)

const (
	msgUsernameLength = "username must be 1-30 characters"
	msgUsernameChars  = "username can't contain emoji or invisible characters"
	msgPasswordLength = "password must be 15-64 characters"
	msgPasswordBytes  = "password must be at most 72 bytes; emoji and non-Latin letters take more than one byte"
	msgDisplayLength  = "display name must be at most 50 characters"
	msgDisplayChars   = "display name can't contain emoji or invisible characters"
)

// wantMessage fails unless err is nil (want == "") or carries exactly the want message.
func wantMessage(t *testing.T, err error, want string) {
	t.Helper()
	switch {
	case want == "" && err != nil:
		t.Fatalf("unexpected error %q", err)
	case want != "" && err == nil:
		t.Fatalf("got no error, want %q", want)
	case want != "" && err.Error() != want:
		t.Fatalf("error = %q, want %q", err, want)
	}
}

// passing names and rejected names, shared by usernames and display names.
var (
	allowedNames = []string{
		"brandon t", "José", "小明", "नमस्ते", "O'Brien-Tan", "€50", "30°C", "© Bran",
	}
	rejectedNames = map[string]string{
		"grinning emoji":        "a😀",
		"emoji with skin tone":  "👍🏽",
		"emoji with variation":  "❤\uFE0F",
		"family with joiners":   "👨\u200D👩\u200D👧",
		"keycap":                "1\uFE0F\u20E3",
		"flag":                  "🇸🇬",
		"star":                  "⭐",
		"null byte":             "a\x00b",
		"newline":               "a\nb",
		"zero-width space":      "a\u200Bb",
		"direction override":    "a\u202Eb",
		"no-break space":        "a\u00A0b",
		"hangul filler":         "a\u3164b",
		"braille blank":         "a\u2800b",
		"musical null notehead": "a\U0001D159b",
		"egyptian blank":        "a\U00013441b",
		"khitan filler":         "a\U00016FE4b",
	}
)

func TestUsername(t *testing.T) {
	t.Run("length boundaries", func(t *testing.T) {
		tests := []struct {
			name  string
			input string
			want  string
		}{
			{"1 character passes", "a", ""},
			{"30 characters pass", strings.Repeat("a", 30), ""},
			{"30 multibyte characters pass", strings.Repeat("名", 30), ""},
			{"empty fails", "", msgUsernameLength},
			{"31 characters fail", strings.Repeat("a", 31), msgUsernameLength},
			{"31 multibyte characters fail", strings.Repeat("名", 31), msgUsernameLength},
			{"length is checked before characters", strings.Repeat("😀", 31), msgUsernameLength},
			{"two characters pass (no minimum above 1)", "ab", ""},
			{"symbol passes", "bad!", ""},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				wantMessage(t, Username(tc.input), tc.want)
			})
		}
	})

	t.Run("allowed characters", func(t *testing.T) {
		for _, name := range allowedNames {
			t.Run(name, func(t *testing.T) {
				wantMessage(t, Username(name), "")
			})
		}
	})

	t.Run("rejected characters", func(t *testing.T) {
		for name, input := range rejectedNames {
			t.Run(name, func(t *testing.T) {
				wantMessage(t, Username(input), msgUsernameChars)
			})
		}
	})
}

func TestPassword(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"15 characters pass", strings.Repeat("a", 15), ""},
		{"64 characters pass", strings.Repeat("a", 64), ""},
		{"14 characters fail", strings.Repeat("a", 14), msgPasswordLength},
		{"65 characters fail", strings.Repeat("a", 65), msgPasswordLength},
		{"empty fails", "", msgPasswordLength},
		{"65 multibyte characters fail on length first", strings.Repeat("密", 65), msgPasswordLength},
		{"25 multibyte characters (75 bytes) fail", strings.Repeat("密", 25), msgPasswordBytes},
		{"24 multibyte characters (72 bytes) pass", strings.Repeat("密", 24), ""},
		{"20 multibyte characters (60 bytes) pass", strings.Repeat("密", 20), ""},
		{"emoji are allowed in passwords", strings.Repeat("😀", 15), ""},
		{"spaces are kept, not trimmed", "  " + strings.Repeat("a", 11) + "  ", ""},
		{"control characters are allowed in passwords", "a\u200Bb\nc" + strings.Repeat("d", 10), ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			wantMessage(t, Password(tc.input), tc.want)
		})
	}
}

func TestNormaliseDisplayName(t *testing.T) {
	str := func(s string) *string { return &s }

	if got := NormaliseDisplayName(nil); got != nil {
		t.Errorf("nil: got %q, want nil", *got)
	}
	if got := NormaliseDisplayName(str("   ")); got != nil {
		t.Errorf("blank: got %q, want nil", *got)
	}
	if got := NormaliseDisplayName(str("  Brandon ")); got == nil || *got != "Brandon" {
		t.Errorf("trim: got %v, want Brandon", got)
	}
}

func TestDisplayName(t *testing.T) {
	str := func(s string) *string { return &s }

	t.Run("no display name passes", func(t *testing.T) {
		wantMessage(t, DisplayName(nil), "")
	})

	t.Run("length boundaries", func(t *testing.T) {
		tests := []struct {
			name  string
			input string
			want  string
		}{
			{"1 character passes", "a", ""},
			{"50 characters pass", strings.Repeat("a", 50), ""},
			{"50 multibyte characters pass", strings.Repeat("名", 50), ""},
			{"51 characters fail", strings.Repeat("a", 51), msgDisplayLength},
			{"51 multibyte characters fail", strings.Repeat("名", 51), msgDisplayLength},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				wantMessage(t, DisplayName(str(tc.input)), tc.want)
			})
		}
	})

	t.Run("allowed characters", func(t *testing.T) {
		for _, name := range allowedNames {
			t.Run(name, func(t *testing.T) {
				wantMessage(t, DisplayName(str(name)), "")
			})
		}
	})

	t.Run("rejected characters", func(t *testing.T) {
		for name, input := range rejectedNames {
			t.Run(name, func(t *testing.T) {
				wantMessage(t, DisplayName(str(input)), msgDisplayChars)
			})
		}
	})
}

func TestConstants(t *testing.T) {
	got := [...]int{MinUsernameLength, MaxUsernameLength, MaxDisplayNameLength, MinPasswordLength, MaxPasswordLength, MaxPasswordBytes}
	want := [...]int{1, 30, 50, 15, 64, 72}
	if got != want {
		t.Fatalf("limits = %v, want %v", got, want)
	}
}
