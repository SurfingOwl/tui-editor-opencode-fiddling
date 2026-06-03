package editor

import (
	"testing"
)

func TestFindSubstring(t *testing.T) {
	tests := []struct {
		line  string
		query string
		want  int
	}{
		{"hello world", "world", 6},
		{"hello world", "hello", 0},
		{"hello world", "xyz", -1},
		{"", "a", -1},
		{"abc", "", -1},
		{"aaaa", "aa", 0},
		{"こんにちは", "にち", 2},
	}
	for _, tc := range tests {
		got := findSubstring([]rune(tc.line), []rune(tc.query))
		if got != tc.want {
			t.Errorf("findSubstring(%q, %q) = %d, want %d", tc.line, tc.query, got, tc.want)
		}
	}
}

func TestFindSubstringFrom(t *testing.T) {
	tests := []struct {
		line  string
		query string
		start int
		want  int
	}{
		{"hello hello", "hello", 0, 0},
		{"hello hello", "hello", 1, 6},
		{"hello hello", "hello", 6, 6},
		{"hello hello", "hello", 7, -1},
		{"aaaa", "aa", 2, 2},
		{"aaaa", "aa", 3, -1},
		{"abc", "abc", 3, -1},
	}
	for _, tc := range tests {
		got := findSubstringFrom([]rune(tc.line), []rune(tc.query), tc.start)
		if got != tc.want {
			t.Errorf("findSubstringFrom(%q, %q, %d) = %d, want %d",
				tc.line, tc.query, tc.start, got, tc.want)
		}
	}
}

func TestSplitJoinRoundTrip(t *testing.T) {
	buf := NewBuffer()
	buf.lines = [][]rune{[]rune("hello world")}

	// Split at position 5
	buf.SplitLine(0, 5)
	if buf.NumLines() != 2 {
		t.Fatalf("after split: got %d lines, want 2", buf.NumLines())
	}
	if string(buf.Line(0)) != "hello" {
		t.Errorf("line 0 = %q, want %q", string(buf.Line(0)), "hello")
	}
	if string(buf.Line(1)) != " world" {
		t.Errorf("line 1 = %q, want %q", string(buf.Line(1)), " world")
	}

	// Join back
	buf.JoinLine(1)
	if buf.NumLines() != 1 {
		t.Fatalf("after join: got %d lines, want 1", buf.NumLines())
	}
	if string(buf.Line(0)) != "hello world" {
		t.Errorf("after join: line 0 = %q, want %q", string(buf.Line(0)), "hello world")
	}
}

func TestSplitJoinWithOtherLines(t *testing.T) {
	buf := NewBuffer()
	buf.lines = [][]rune{
		[]rune("abcdef"),
		[]rune("second"),
		[]rune("third"),
	}

	// Split line 0 at position 3
	buf.SplitLine(0, 3)
	want := []string{"abc", "def", "second", "third"}
	if buf.NumLines() != 4 {
		t.Fatalf("after split: got %d lines, want 4", buf.NumLines())
	}
	for i, w := range want {
		if string(buf.Line(i)) != w {
			t.Errorf("line %d = %q, want %q", i, string(buf.Line(i)), w)
		}
	}

	// Join line 1 (the right part of the split back to line 0)
	buf.JoinLine(1)
	want2 := []string{"abcdef", "second", "third"}
	if buf.NumLines() != 3 {
		t.Fatalf("after join: got %d lines, want 3", buf.NumLines())
	}
	for i, w := range want2 {
		if string(buf.Line(i)) != w {
			t.Errorf("line %d = %q, want %q", i, string(buf.Line(i)), w)
		}
	}
}

func TestSplitJoinDuplicationCheck(t *testing.T) {
	// Simulate: type "ab", Enter, Backspace → should get back "ab" with no duplication
	buf := NewBuffer()
	buf.lines = [][]rune{[]rune("ab")}

	// Enter at end of line
	buf.SplitLine(0, 2)
	got := make([]string, buf.NumLines())
	for i := 0; i < buf.NumLines(); i++ {
		got[i] = string(buf.Line(i))
	}
	want := []string{"ab", ""}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("after Enter: line %d = %q, want %q", i, got[i], w)
		}
	}

	// Backspace joins lines
	buf.JoinLine(1)
	got2 := make([]string, buf.NumLines())
	for i := 0; i < buf.NumLines(); i++ {
		got2[i] = string(buf.Line(i))
	}
	want2 := []string{"ab"}
	for i, w := range want2 {
		if got2[i] != w {
			t.Errorf("after Backspace: line %d = %q, want %q (duplication detected!)", i, got2[i], w)
		}
	}
	if buf.NumLines() != 1 {
		t.Errorf("after Backspace: got %d lines, want 1 (extra lines = duplication)", buf.NumLines())
	}
}

func TestSplitJoinMiddleOfLine(t *testing.T) {
	buf := NewBuffer()
	buf.lines = [][]rune{[]rune("hello world")}

	// Split at 5
	buf.SplitLine(0, 5)
	// Join back
	buf.JoinLine(1)

	if buf.NumLines() != 1 {
		t.Fatalf("got %d lines, want 1", buf.NumLines())
	}
	got := string(buf.Line(0))
	if got != "hello world" {
		t.Errorf("got %q, want %q (duplication detected!)", got, "hello world")
	}
}
