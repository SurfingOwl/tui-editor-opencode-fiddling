package editor

import (
	"strings"
	"testing"
)

func TestHighlightGoKeywords(t *testing.T) {
	cfg := langFromExt("test.go")
	if cfg == nil {
		t.Fatal("langFromExt returned nil for .go")
	}

	tests := []struct {
		input string
		want  []string // ANSI substrings expected in output
	}{
		{
			input: "package main",
			want:  []string{string(hlKeyword)},
		},
		{
			input: "func main() {}",
			want:  []string{string(hlKeyword)},
		},
		{
			input: `fmt.Println("hello")`,
			want:  []string{string(hlString)},
		},
		{
			input: "var x int = 42",
			want:  []string{string(hlKeyword), string(hlType), string(hlNumber)},
		},
		{
			input: "// this is a comment",
			want:  []string{string(hlComment)},
		},
		{
			input: `s := "quoted string"`,
			want:  []string{string(hlString)},
		},
	}

	// We need an Editor with hlLang set. Create a minimal one.
	e := &Editor{hlLang: cfg, buffer: NewBuffer()}
	e.buffer.lines = make([][]rune, 1)
	for _, tc := range tests {
		e.buffer.lines[0] = []rune(tc.input)
		out := e.highlightLine(0)
		for _, ansi := range tc.want {
			if !strings.Contains(string(out), ansi) {
				t.Errorf("highlightLine(%q) missing %q\n  got: %q", tc.input, ansi, string(out))
			}
		}
	}
}

func TestHighlightNoMatch(t *testing.T) {
	cfg := langFromExt("test.go")
	e := &Editor{hlLang: cfg, buffer: NewBuffer()}
	e.buffer.lines = [][]rune{[]rune("just plain text")}

	out := e.highlightLine(0)
	if strings.Contains(string(out), string(hlKeyword)) {
		t.Errorf("plain text should not contain keyword ANSI codes")
	}
}

func TestLangFromExt(t *testing.T) {
	tests := []struct {
		file string
		ok   bool
	}{
		{"main.go", true},
		{"test.py", true},
		{"app.js", true},
		{"lib.rs", true},
		{"file.txt", false},
		{"Makefile", false},
		{"", false},
	}
	for _, tc := range tests {
		cfg := langFromExt(tc.file)
		if (cfg != nil) != tc.ok {
			t.Errorf("langFromExt(%q) = %v, want ok=%v", tc.file, cfg != nil, tc.ok)
		}
	}
}

func TestHighlightAnsiReset(t *testing.T) {
	cfg := langFromExt("test.go")
	e := &Editor{hlLang: cfg, buffer: NewBuffer()}
	e.buffer.lines = [][]rune{[]rune(`func main() { fmt.Println("hi") }`)}

	out := e.highlightLine(0)
	s := string(out)
	if !strings.HasSuffix(s, string(hlDefault)) {
		t.Errorf("highlighted output should end with default color reset\n  got: %q", s)
	}
}
