package cmd

import (
	"bufio"
	"io"
	"strings"
	"testing"
)

func TestSplitCSV(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"two items", "go,rust", []string{"go", "rust"}},
		{"trims spaces", "go, rust, python", []string{"go", "rust", "python"}},
		{"empty string", "", []string{}},
		{"single item", "go", []string{"go"}},
		{"empty parts filtered", ",,", []string{}},
		{"whitespace trimmed and empty filtered", " go , ", []string{"go"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := splitCSV(tt.input)
			if len(got) != len(tt.want) {
				t.Fatalf("splitCSV(%q) = %v (len %d), want %v (len %d)", tt.input, got, len(got), tt.want, len(tt.want))
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("splitCSV(%q)[%d] = %q, want %q", tt.input, i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestPromptList(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		current []string
		want    []string
		wantErr bool
	}{
		{"user types values", "go, rust\n", nil, []string{"go", "rust"}, false},
		{"empty keeps current", "\n", []string{"go"}, []string{"go"}, false},
		{"new value no current", "python\n", nil, []string{"python"}, false},
		{"EOF returns current and error", "", []string{"go"}, []string{"go"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bufio.NewReader(strings.NewReader(tt.input))
			got, err := promptList(reader, "test", tt.current)
			if (err != nil) != tt.wantErr {
				t.Fatalf("promptList() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && err != io.EOF {
				t.Errorf("promptList() expected io.EOF, got %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("promptList() = %v (len %d), want %v (len %d)", got, len(got), tt.want, len(tt.want))
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("promptList()[%d] = %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestPromptInt(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		current int
		want    int
		wantErr bool
	}{
		{"valid number", "42\n", 0, 42, false},
		{"empty keeps current", "\n", 10, 10, false},
		{"invalid parse keeps current", "abc\n", 5, 5, false},
		{"negative rejected keeps current", "-5\n", 7, 7, false},
		{"EOF returns current and error", "", 3, 3, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bufio.NewReader(strings.NewReader(tt.input))
			got, err := promptInt(reader, "test", tt.current)
			if (err != nil) != tt.wantErr {
				t.Fatalf("promptInt() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && err != io.EOF {
				t.Errorf("promptInt() expected io.EOF, got %v", err)
			}
			if got != tt.want {
				t.Errorf("promptInt() = %d, want %d", got, tt.want)
			}
		})
	}
}
