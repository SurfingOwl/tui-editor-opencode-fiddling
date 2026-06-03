package editor

import (
	"fmt"
	"os"
)

func (e *Editor) refreshScreen() {
	e.scroll()

	var buf []byte
	buf = append(buf, '\x1b', '[', '?', '2', '5', 'l') // hide cursor
	buf = append(buf, '\x1b', '[', 'H')                  // home
	buf = append(buf, '\x1b', '[', '2', 'J')             // clear entire screen

	e.drawRows(&buf)
	e.drawMessageBar(&buf)
	e.drawStatusBar(&buf)

	screenRow := e.cy - e.rowOffset + 1
	screenCol := e.cx - e.colOffset + 1
	cursor := fmt.Sprintf("\x1b[%d;%dH", screenRow, screenCol)
	buf = append(buf, cursor...)

	buf = append(buf, '\x1b', '[', '?', '2', '5', 'h') // show cursor
	os.Stdout.Write(buf)
}

func (e *Editor) drawRows(buf *[]byte) {
	for row := 0; row < e.screenHeight-2; row++ {
		fileRow := e.rowOffset + row
		if fileRow >= e.buffer.NumLines() {
			*buf = append(*buf, '~')
		} else {
			hl := e.highlightLine(fileRow)
			if e.colOffset > 0 && len(hl) > e.colOffset {
				hl = hl[e.colOffset:]
			}
			if len(hl) > e.screenWidth {
				hl = hl[:e.screenWidth]
			}
			*buf = append(*buf, hl...)
		}
		*buf = append(*buf, '\x1b', '[', 'K')
		*buf = append(*buf, '\r', '\n')
	}
}

func (e *Editor) drawMessageBar(buf *[]byte) {
	*buf = append(*buf, '\x1b', '[', 'K')
	if e.message != "" {
		*buf = append(*buf, []byte(e.message)...)
	}
	*buf = append(*buf, '\r', '\n')
}

func (e *Editor) drawStatusBar(buf *[]byte) {
	*buf = append(*buf, '\x1b', '[', '7', 'm')

	filename := e.filename
	if filename == "" {
		filename = "[No Name]"
	}
	dirty := ""
	if e.dirty {
		dirty = " (modified)"
	}
	left := fmt.Sprintf(" %s%s", filename, dirty)
	right := fmt.Sprintf(" %d/%d ", e.cy+1, e.buffer.NumLines())
	padding := e.screenWidth - len(left) - len(right)
	if padding < 1 {
		padding = 1
	}
	for i := 0; i < padding; i++ {
		left += " "
	}
	*buf = append(*buf, left...)
	*buf = append(*buf, right...)

	*buf = append(*buf, '\x1b', '[', 'm')
}

func (e *Editor) scroll() {
	if e.cy < e.rowOffset {
		e.rowOffset = e.cy
	}
	if e.cy >= e.rowOffset+e.screenHeight-2 {
		e.rowOffset = e.cy - e.screenHeight + 3
	}
	if e.cx < e.colOffset {
		e.colOffset = e.cx
	}
	if e.cx >= e.colOffset+e.screenWidth {
		e.colOffset = e.cx - e.screenWidth + 1
	}
}
