package lang

import "testing"

func TestSuggest(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"exact match", "go", ""},
		{"exact match caps", "Go", ""},
		{"typo javacript", "javacript", "javascript"},
		{"typo typescrip", "typescrip", "typescript"},
		{"typo pythn", "pythn", "python"},
		{"typo rub", "rub", "ruby"},
		{"typo ruust", "ruust", "rust"},
		{"unknown gibberish", "xyzzyplugh", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Suggest(tt.input)
			if got != tt.want {
				t.Errorf("Suggest(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestCheckAll(t *testing.T) {
	fixes := CheckAll([]string{"go", "javacript", "typescript", "pythn"})
	if len(fixes) != 2 {
		t.Fatalf("expected 2 fixes, got %d: %v", len(fixes), fixes)
	}
	if fixes["javacript"] != "javascript" {
		t.Errorf("javacript → %q, want javascript", fixes["javacript"])
	}
	if fixes["pythn"] != "python" {
		t.Errorf("pythn → %q, want python", fixes["pythn"])
	}
}
