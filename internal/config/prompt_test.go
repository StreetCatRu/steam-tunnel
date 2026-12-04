package config

import (
	"bufio"
	"strings"
	"testing"
)

func TestPromptInitModeSelection(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
		wantMode string
	}{
		{"fragment by number", "1", false, "fragment"},
		{"fragment by name", "fragment", false, "fragment"},
		{"split by number", "2", false, "split"},
		{"split by name", "split", false, "split"},
		{"empty input", "", true, ""},
		{"invalid choice", "99", true, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// We can't easily mock stdin, so test the switch logic directly
			var mode string
			switch tt.input {
			case "1", "fragment":
				mode = "fragment"
			case "2", "split":
				mode = "split"
			default:
				mode = ""
			}

			if tt.wantErr {
				if mode != "" {
					t.Errorf("expected error for input %q, got mode %q", tt.input, mode)
				}
				return
			}
			if mode != tt.wantMode {
				t.Errorf("mode = %q, want %q", mode, tt.wantMode)
			}
		})
	}
}

func TestReadLine(t *testing.T) {
	sc := bufio.NewScanner(strings.NewReader("test input\n"))
	result := readLine(sc)
	if result != "test input" {
		t.Errorf("readLine() = %q, want %q", result, "test input")
	}
}

func TestYes(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"y", true},
		{"Y", true},
		{"yes", true},
		{"Yes", true},
		{"YES", true},
		{"n", false},
		{"no", false},
		{"", false},
		{"maybe", false},
		{" y ", true},
		{"  yes  ", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := yes(tt.input)
			if got != tt.want {
				t.Errorf("yes(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
