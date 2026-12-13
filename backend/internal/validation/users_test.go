package validation

import (
	"strings"
	"testing"
)

func TestUsername(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid", "brandon_t", false},
		{"minimum length", "abc", false},
		{"maximum length", strings.Repeat("a", 30), false},
		{"too short", "ab", true},
		{"too long", strings.Repeat("a", 31), true},
		{"space", "bad name", true},
		{"symbol", "bad!", true},
		{"non-ascii", "brandón", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := Username(tc.input); (err != nil) != tc.wantErr {
				t.Fatalf("Username(%q) error = %v, wantErr %v", tc.input, err, tc.wantErr)
			}
		})
	}
}

func TestPassword(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid", "hunter2hunter2", false},
		{"too short", "short", true},
		{"72 bytes", strings.Repeat("a", 72), false},
		{"73 bytes", strings.Repeat("a", 73), true},
		// 25 characters but 75 bytes: the limit is bcrypt's byte limit.
		{"multibyte over 72 bytes", strings.Repeat("密", 25), true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := Password(tc.input); (err != nil) != tc.wantErr {
				t.Fatalf("Password error = %v, wantErr %v", err, tc.wantErr)
			}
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

func TestDisplayNameLength(t *testing.T) {
	ok := strings.Repeat("名", 50) // 50 characters, 150 bytes: counted in characters
	tooLong := strings.Repeat("a", 51)
	if err := DisplayName(&ok); err != nil {
		t.Errorf("50 characters: unexpected error %v", err)
	}
	if err := DisplayName(&tooLong); err == nil {
		t.Error("51 characters: expected error")
	}
}
