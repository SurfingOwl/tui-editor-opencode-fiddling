# terminal-editor

A minimal terminal text editor in Go. Single binary, single `editor` package.

## Commands

```sh
go build ./...            # build binary
go test ./editor/         # run all tests (no integration deps)
go run . [filename]       # launch editor
```

## Project layout

- `main.go` — entrypoint: `editor.NewEditor(filename)` → `e.Run()` → main loop
- `editor/` — all editor logic in one package (9 files)

| File | Role |
|------|------|
| `editor.go` | `Editor` struct, `Run()` loop, `processKey` dispatch |
| `input.go` | `ReadKey()` with escape-sequence decoder + `syscall.Select` timeout for bare Escape |
| `output.go` | Screen rendering: `refreshScreen`, `drawRows`, `drawMessageBar`, `drawStatusBar`, `scroll` |
| `buffer.go` | `Buffer` as `[][]rune` — insert/delete/split/join lines |
| `fileio.go` | `Open()` (tab→4spaces on load), `Save()` |
| `terminal.go` | `EnableRawMode` / `RestoreRawMode` via `golang.org/x/term`, `GetWindowSize` |
| `highlight.go` | Syntax highlighting: keyword/type/builtin sets for `.go`, `.py`, `.js`, `.rs` |

## Keybindings

| Key | Action |
|-----|--------|
| Arrow / Home / End / PgUp / PgDn | Navigation |
| Typing | Insert at cursor |
| Enter | Split line |
| Backspace | Delete before cursor / join lines |
| Tab | Insert 4 spaces |
| Ctrl+S | Save |
| Ctrl+W | Incremental search (Enter = find next, Escape = cancel) |
| Ctrl+Q | Quit (requires second press when dirty) |

## Testing quirks

- Tests are pure logic (`editor_test.go`, `highlight_test.go`) — no terminal dependency
- All tests pass in non-interactive environments
- No integration tests; manual verification requires a real terminal
