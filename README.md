# te — Terminal Editor

A minimal terminal text editor built in Go. Single binary, no runtime deps.

## Disclaimer

This project has no affiliation to opencode nor anomalyco. It is only a test of the product.

## Install

```sh
go install github.com/arthur/terminal-editor@latest
```

Or build from source:

```sh
git clone <url> && cd terminal-editor
go build -o te .
```

## Usage

```sh
./te              # blank buffer
./te file.txt     # open file
```

## Keybindings

| Key | Action |
|-----|--------|
| Arrows, Home, End, PgUp, PgDn | Cursor movement |
| Typing | Insert text |
| Enter / Backspace | Split / join lines |
| Tab | Insert 4 spaces |
| Ctrl+S | Save |
| Ctrl+W | Incremental search |
| Ctrl+Q | Quit |

### Search mode

`Ctrl+W` enters search. Type to find the first match. `Enter` jumps to the next occurrence. `Escape` exits and keeps the cursor at the current match.

## Features

- Syntax highlighting for Go, Python, JavaScript, Rust
- Incremental search with wrap-around
- Dirty-file tracking and quit confirmation
- Tab indentation expanded to 4 spaces on load

## Project structure

```
main.go          # entry point
editor/
  editor.go      # main loop and key dispatch
  buffer.go      # text buffer ([][]rune)
  input.go       # raw key input and escape sequences
  output.go      # screen rendering
  terminal.go    # raw mode and window size
  fileio.go      # file open/save
  highlight.go   # syntax highlighting
```

## Tests

```sh
go test ./editor/
```

All tests are pure logic with no terminal dependency.
