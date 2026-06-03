package editor

type Buffer struct {
	lines [][]rune
}

func NewBuffer() *Buffer {
	return &Buffer{
		lines: [][]rune{{}},
	}
}

func (b *Buffer) NumLines() int {
	return len(b.lines)
}

func (b *Buffer) LineLength(row int) int {
	if row < 0 || row >= len(b.lines) {
		return 0
	}
	return len(b.lines[row])
}

func (b *Buffer) Line(row int) []rune {
	if row < 0 || row >= len(b.lines) {
		return nil
	}
	return b.lines[row]
}

func (b *Buffer) InsertRune(row, col int, r rune) {
	line := b.lines[row]
	newLine := make([]rune, len(line)+1)
	copy(newLine, line[:col])
	newLine[col] = r
	copy(newLine[col+1:], line[col:])
	b.lines[row] = newLine
}

func (b *Buffer) DeleteRune(row, col int) {
	line := b.lines[row]
	if col >= len(line) {
		return
	}
	newLine := make([]rune, len(line)-1)
	copy(newLine, line[:col])
	copy(newLine[col:], line[col+1:])
	b.lines[row] = newLine
}

func (b *Buffer) SplitLine(row, col int) {
	line := b.lines[row]
	left := make([]rune, col)
	copy(left, line[:col])
	right := make([]rune, len(line)-col)
	copy(right, line[col:])

	newLines := make([][]rune, len(b.lines)+1)
	copy(newLines, b.lines[:row])
	newLines[row] = left
	newLines[row+1] = right
	copy(newLines[row+2:], b.lines[row+1:])
	b.lines = newLines
}

func (b *Buffer) JoinLine(row int) {
	if row <= 0 || row >= len(b.lines) {
		return
	}
	prev := b.lines[row-1]
	curr := b.lines[row]
	newLine := make([]rune, len(prev)+len(curr))
	copy(newLine, prev)
	copy(newLine[len(prev):], curr)

	newLines := make([][]rune, len(b.lines)-1)
	copy(newLines, b.lines[:row-1])
	newLines[row-1] = newLine
	copy(newLines[row:], b.lines[row+1:])
	b.lines = newLines
}
