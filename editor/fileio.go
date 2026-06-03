package editor

import (
	"os"
	"strings"
)

func Open(filename string) (*Buffer, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")

	runeLines := make([][]rune, len(lines))
	for i, line := range lines {
		line = strings.TrimRight(line, "\r")
		line = strings.ReplaceAll(line, "\t", "    ")
		runeLines[i] = []rune(line)
	}

	return &Buffer{lines: runeLines}, nil
}

func Save(filename string, b *Buffer) error {
	var sb strings.Builder
	for i, line := range b.lines {
		if i > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString(string(line))
	}
	return os.WriteFile(filename, []byte(sb.String()), 0644)
}
