package editor

import (
	"os"

	"golang.org/x/term"
)

func EnableRawMode() (*term.State, error) {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return nil, err
	}
	return oldState, nil
}

func RestoreRawMode(state *term.State) error {
	return term.Restore(int(os.Stdin.Fd()), state)
}

func GetWindowSize() (width, height int, err error) {
	return term.GetSize(int(os.Stdout.Fd()))
}
