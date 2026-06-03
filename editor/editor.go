package editor

import (
	"fmt"

	"golang.org/x/term"
)

type Editor struct {
	origTermState *term.State
	screenWidth   int
	screenHeight  int
	running       bool
	cx, cy        int
	rowOffset     int
	colOffset     int
	filename      string
	dirty         bool
	quitting      bool
	message       string
	buffer        *Buffer
	hlLang        *hlLang
	searching     bool
	searchQuery   []rune
	searchStartCy int
	searchStartCx int
}

func NewEditor(filename string) (*Editor, error) {
	w, h, err := GetWindowSize()
	if err != nil {
		return nil, fmt.Errorf("get window size: %w", err)
	}

	e := &Editor{
		screenWidth:  w,
		screenHeight: h,
		filename:     filename,
	}

	if filename != "" {
		buf, err := Open(filename)
		if err != nil {
			return nil, fmt.Errorf("open %s: %w", filename, err)
		}
		e.buffer = buf
		e.hlLang = langFromExt(filename)
	} else {
		e.buffer = NewBuffer()
	}

	return e, nil
}

func (e *Editor) Run() error {
	oldState, err := EnableRawMode()
	if err != nil {
		return fmt.Errorf("enable raw mode: %w", err)
	}
	defer RestoreRawMode(oldState)
	e.origTermState = oldState

	e.running = true
	for e.running {
		e.refreshScreen()

		key, err := ReadKey()
		if err != nil {
			return fmt.Errorf("read key: %w", err)
		}

		e.processKey(key)
	}

	return nil
}

func (e *Editor) processKey(key Key) {
	if e.searching {
		e.processSearchKey(key)
		return
	}

	if key == KeyCtrlQ {
		if e.dirty && !e.quitting {
			e.quitting = true
			e.message = "Unsaved changes. Ctrl+Q again to discard and quit."
			return
		}
		e.running = false
		return
	}

	if e.quitting {
		e.quitting = false
		e.message = ""
	}

	switch key {
	case KeyCtrlS:
		if e.filename == "" {
			break
		}
		if err := Save(e.filename, e.buffer); err != nil {
			e.message = "Save failed!"
			break
		}
		e.dirty = false
		e.message = "Saved."

	case KeyCtrlW:
		e.searching = true
		e.searchQuery = nil
		e.message = "Search: "
		e.searchStartCy = e.cy
		e.searchStartCx = e.cx

	case KeyArrowUp:
		if e.cy > 0 {
			e.cy--
		}
		if e.cx > e.buffer.LineLength(e.cy) {
			e.cx = e.buffer.LineLength(e.cy)
		}

	case KeyArrowDown:
		if e.cy < e.buffer.NumLines()-1 {
			e.cy++
		}
		if e.cx > e.buffer.LineLength(e.cy) {
			e.cx = e.buffer.LineLength(e.cy)
		}

	case KeyArrowRight:
		if e.cx < e.buffer.LineLength(e.cy) {
			e.cx++
		} else if e.cy < e.buffer.NumLines()-1 {
			e.cy++
			e.cx = 0
		}

	case KeyArrowLeft:
		if e.cx > 0 {
			e.cx--
		} else if e.cy > 0 {
			e.cy--
			e.cx = e.buffer.LineLength(e.cy)
		}

	case KeyHome:
		e.cx = 0

	case KeyEnd:
		e.cx = e.buffer.LineLength(e.cy)

	case KeyPageUp:
		e.cy -= e.screenHeight - 2
		if e.cy < 0 {
			e.cy = 0
		}
		if e.cx > e.buffer.LineLength(e.cy) {
			e.cx = e.buffer.LineLength(e.cy)
		}

	case KeyPageDown:
		e.cy += e.screenHeight - 2
		if e.cy >= e.buffer.NumLines() {
			e.cy = e.buffer.NumLines() - 1
		}
		if e.cx > e.buffer.LineLength(e.cy) {
			e.cx = e.buffer.LineLength(e.cy)
		}

	case KeyTab:
		for i := 0; i < 4; i++ {
			e.buffer.InsertRune(e.cy, e.cx, ' ')
			e.cx++
		}
		e.dirty = true

	case KeyEnter:
		e.buffer.SplitLine(e.cy, e.cx)
		e.cy++
		e.cx = 0
		e.dirty = true

	case KeyBackspace:
		if e.cx > 0 {
			e.cx--
			e.buffer.DeleteRune(e.cy, e.cx)
			e.dirty = true
		} else if e.cy > 0 {
			e.cy--
			e.cx = e.buffer.LineLength(e.cy)
			e.buffer.JoinLine(e.cy + 1)
			e.dirty = true
		}

	default:
		if key >= 32 && key <= 126 {
			e.buffer.InsertRune(e.cy, e.cx, rune(key))
			e.cx++
			e.dirty = true
		}
	}
}

func (e *Editor) processSearchKey(key Key) {
	switch key {
	case KeyEnter:
		if len(e.searchQuery) > 0 {
			e.cx++
			if e.cx > e.buffer.LineLength(e.cy) {
				e.cy++
				e.cx = 0
				if e.cy >= e.buffer.NumLines() {
					e.cy = 0
				}
			}
			e.runSearch()
		}

	case KeyEscape:
		e.searching = false
		e.message = ""

	case KeyBackspace:
		if len(e.searchQuery) > 0 {
			e.searchQuery = e.searchQuery[:len(e.searchQuery)-1]
		}
		e.runSearch()

	default:
		if key >= 32 && key <= 126 {
			e.searchQuery = append(e.searchQuery, rune(key))
			e.runSearch()
		}
	}

	if e.searching {
		e.message = "Search: " + string(e.searchQuery)
	}
}

func (e *Editor) runSearch() {
	if len(e.searchQuery) == 0 {
		return
	}

	for row := e.cy; row < e.buffer.NumLines(); row++ {
		line := e.buffer.Line(row)
		start := 0
		if row == e.cy {
			start = e.cx
		}
		if col := findSubstringFrom(line, e.searchQuery, start); col >= 0 {
			e.cy = row
			e.cx = col
			return
		}
	}
	for row := 0; row < e.cy; row++ {
		line := e.buffer.Line(row)
		if col := findSubstring(line, e.searchQuery); col >= 0 {
			e.cy = row
			e.cx = col
			return
		}
	}
}

func findSubstring(line, query []rune) int {
	if len(query) == 0 {
		return -1
	}
	for i := 0; i <= len(line)-len(query); i++ {
		match := true
		for j := 0; j < len(query); j++ {
			if line[i+j] != query[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func findSubstringFrom(line, query []rune, start int) int {
	if len(query) == 0 || start > len(line) {
		return -1
	}
	for i := start; i <= len(line)-len(query); i++ {
		match := true
		for j := 0; j < len(query); j++ {
			if line[i+j] != query[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
