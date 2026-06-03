package editor

import (
	"os"
	"syscall"
	"time"
)

type Key int

const (
	KeyNull Key = 0

	KeyCtrlA Key = 1
	KeyCtrlB Key = 2
	KeyCtrlC Key = 3
	KeyCtrlD Key = 4
	KeyCtrlE Key = 5
	KeyCtrlF Key = 6
	KeyCtrlG Key = 7
	KeyCtrlH Key = 8
	KeyTab   Key = 9
	KeyCtrlJ Key = 10
	KeyCtrlK Key = 11
	KeyCtrlL Key = 12
	KeyEnter Key = 13
	KeyCtrlN Key = 14
	KeyCtrlO Key = 15
	KeyCtrlP Key = 16
	KeyCtrlQ Key = 17
	KeyCtrlR Key = 18
	KeyCtrlS Key = 19
	KeyCtrlT Key = 20
	KeyCtrlU Key = 21
	KeyCtrlV Key = 22
	KeyCtrlW Key = 23
	KeyCtrlX Key = 24
	KeyCtrlY Key = 25
	KeyCtrlZ Key = 26

	KeySpecial Key = 256 + iota
	KeyEscape
	KeyBackspace
	KeyArrowUp
	KeyArrowDown
	KeyArrowRight
	KeyArrowLeft
	KeyPageUp
	KeyPageDown
	KeyHome
	KeyEnd
	KeyDelete
)

func waitForInput(fd int, timeout time.Duration) bool {
	rfds := &syscall.FdSet{}
	rfds.Bits[fd/64] |= 1 << uint(fd%64)

	tv := syscall.NsecToTimeval(timeout.Nanoseconds())
	n, err := syscall.Select(fd+1, rfds, nil, nil, &tv)
	return n > 0 && err == nil
}

func ReadKey() (Key, error) {
	buf := make([]byte, 1)
	for {
		_, err := os.Stdin.Read(buf)
		if err != nil {
			return KeyNull, err
		}

		switch {
		case buf[0] == 27:
			if !waitForInput(int(os.Stdin.Fd()), 100*time.Millisecond) {
				return KeyEscape, nil
			}
			seq := make([]byte, 2)
			n, _ := os.Stdin.Read(seq)
			if n < 2 || seq[0] != '[' {
				return KeyEscape, nil
			}
			switch seq[1] {
			case 'A':
				return KeyArrowUp, nil
			case 'B':
				return KeyArrowDown, nil
			case 'C':
				return KeyArrowRight, nil
			case 'D':
				return KeyArrowLeft, nil
			case 'H':
				return KeyHome, nil
			case 'F':
				return KeyEnd, nil
			default:
				if seq[1] >= '0' && seq[1] <= '9' {
					seq2 := make([]byte, 1)
					_, err := os.Stdin.Read(seq2)
					if err != nil {
						return KeyNull, nil
					}
					if seq2[0] == '~' {
						switch seq[1] {
						case '1', '7':
							return KeyHome, nil
						case '4', '8':
							return KeyEnd, nil
						case '3':
							return KeyDelete, nil
						case '5':
							return KeyPageUp, nil
						case '6':
							return KeyPageDown, nil
						}
					}
				}
				return KeyNull, nil
			}

		case buf[0] == 13:
			return KeyEnter, nil

		case buf[0] == 127:
			return KeyBackspace, nil

		case buf[0] >= 1 && buf[0] <= 26:
			return Key(buf[0]), nil

		default:
			return Key(buf[0]), nil
		}
	}
}
