package termsafe

import "testing"

func TestClean(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"plain text untouched", "Fix login – café 🎉", "Fix login – café 🎉"},
		{"tab and newline kept", "a\tb\nc", "a\tb\nc"},
		{"ANSI CSI neutralised", "x\x1b[2Jy", "x[2Jy"},
		{"OSC title and BEL removed", "\x1b]0;pwned\x07ok", "]0;pwnedok"},
		{"C1 CSI removed", "a\u009b31mb", "a31mb"},
		{"bidi override removed", "user\u202egnp.exe", "usergnp.exe"},
		{"bidi isolates removed", "a\u2066b\u2069c", "abc"},
		{"bidi marks removed", "a\u200Eb\u200Fc\u061Cd", "abcd"},
		{"line separators removed", "a\u2028b\u2029c", "abc"},
		{"emoji ZWJ kept", "👩‍💻", "👩‍💻"},
	}
	for _, tt := range tests {
		if got := Clean(tt.in); got != tt.want {
			t.Errorf("%s: Clean(%q) = %q, want %q", tt.name, tt.in, got, tt.want)
		}
	}
}

func TestLine(t *testing.T) {
	if got := Line("v1\n- [99] Injected\t\x1b[31mred"); got != "v1 - [99] Injected [31mred" {
		t.Errorf("Line = %q", got)
	}
}

func TestLines(t *testing.T) {
	if got := Lines([]string{"a\nb", "c"}); len(got) != 2 || got[0] != "a b" || got[1] != "c" {
		t.Errorf("Lines = %q", got)
	}
}
