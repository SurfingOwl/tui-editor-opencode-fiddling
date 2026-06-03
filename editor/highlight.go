package editor

import (
	"strings"
)

type hlColor string

const (
	hlDefault hlColor = "\x1b[39m"
	hlKeyword hlColor = "\x1b[38;5;68m"
	hlString  hlColor = "\x1b[38;5;28m"
	hlComment hlColor = "\x1b[38;5;245m"
	hlNumber  hlColor = "\x1b[38;5;214m"
	hlType    hlColor = "\x1b[38;5;44m"
	hlBuiltin hlColor = "\x1b[38;5;134m"
)

type hlLang struct {
	keywords  map[string]bool
	types     map[string]bool
	builtins  map[string]bool
	comment   string
	commentB  string // multi-line comment start (optional)
	commentE  string // multi-line comment end (optional)
}

var hlConfigs = map[string]*hlLang{
	".go": {
		keywords: strSet(
			"break", "case", "chan", "const", "continue", "default", "defer",
			"else", "fallthrough", "for", "func", "go", "goto", "if",
			"import", "interface", "map", "package", "range", "return",
			"select", "struct", "switch", "type", "var",
		),
		types: strSet(
			"bool", "byte", "complex64", "complex128", "error", "float32",
			"float64", "int", "int8", "int16", "int32", "int64",
			"rune", "string", "uint", "uint8", "uint16", "uint32", "uint64",
			"uintptr", "any",
		),
		builtins: strSet(
			"append", "cap", "close", "copy", "delete", "len", "make",
			"new", "panic", "print", "println", "recover",
		),
		comment:  "//",
		commentB: "/*",
		commentE: "*/",
	},
	".py": {
		keywords: strSet(
			"and", "as", "assert", "async", "await", "break", "class",
			"continue", "def", "del", "elif", "else", "except", "finally",
			"for", "from", "global", "if", "import", "in", "is", "lambda",
			"nonlocal", "not", "or", "pass", "raise", "return", "try",
			"while", "with", "yield",
		),
		types: strSet(
			"bool", "bytes", "dict", "float", "frozenset", "int",
			"list", "None", "set", "str", "tuple",
		),
		builtins: strSet(
			"abs", "all", "any", "bin", "chr", "dir", "enumerate", "eval",
			"exec", "filter", "format", "getattr", "hasattr", "hash", "hex",
			"id", "input", "isinstance", "issubclass", "iter", "len", "map",
			"max", "min", "next", "oct", "open", "ord", "pow", "print",
			"range", "repr", "reversed", "round", "setattr", "slice",
			"sorted", "staticmethod", "sum", "super", "type", "vars", "zip",
		),
		comment: "#",
	},
	".js": {
		keywords: strSet(
			"async", "await", "break", "case", "catch", "class", "const",
			"continue", "debugger", "default", "delete", "do", "else",
			"export", "extends", "finally", "for", "function", "if",
			"import", "in", "instanceof", "let", "new", "of", "return",
			"static", "super", "switch", "this", "throw", "try", "typeof",
			"var", "void", "while", "with", "yield",
		),
		types: strSet(
			"Array", "bigint", "boolean", "Date", "Error", "Infinity",
			"Map", "NaN", "null", "number", "Object", "RegExp",
			"Set", "string", "Symbol", "undefined", "WeakMap", "WeakSet",
		),
		builtins: strSet(
			"console", "document", "eval", "fetch", "isNaN", "JSON",
			"localStorage", "Math", "parseFloat", "parseInt", "Promise",
			"require", "setTimeout", "window",
		),
		comment:  "//",
		commentB: "/*",
		commentE: "*/",
	},
	".rs": {
		keywords: strSet(
			"as", "async", "await", "break", "const", "continue", "crate",
			"else", "enum", "extern", "false", "fn", "for", "if", "impl",
			"in", "let", "loop", "match", "mod", "move", "mut", "pub",
			"ref", "return", "self", "Self", "static", "struct", "super",
			"trait", "true", "type", "unsafe", "use", "where", "while",
		),
		types: strSet(
			"bool", "char", "f32", "f64", "i8", "i16", "i32", "i64",
			"i128", "isize", "str", "String", "u8", "u16", "u32", "u64",
			"u128", "usize", "Vec",
		),
		builtins: strSet(
			"Box", "Clone", "Copy", "Debug", "Display", "Drop", "Eq",
			"Option", "Ord", "PartialEq", "PartialOrd", "Result",
			"Some", "None", "Ok", "Err",
		),
		comment:  "//",
		commentB: "/*",
		commentE: "*/",
	},
}

func strSet(strs ...string) map[string]bool {
	m := make(map[string]bool, len(strs))
	for _, s := range strs {
		m[s] = true
	}
	return m
}

func langFromExt(filename string) *hlLang {
	for ext, cfg := range hlConfigs {
		if strings.HasSuffix(filename, ext) {
			return cfg
		}
	}
	return nil
}

func (e *Editor) highlightLine(row int) []byte {
	line := e.buffer.Line(row)
	if e.hlLang == nil || len(line) == 0 {
		return []byte(string(line))
	}

	var out []byte
	var cur hlColor

	flush := func(c hlColor) {
		if cur != c {
			out = append(out, string(c)...)
			cur = c
		}
	}

	i := 0
	for i < len(line) {
		ch := line[i]

		if e.hlLang.comment != "" && strings.HasPrefix(string(line[i:]), e.hlLang.comment) {
			flush(hlComment)
			out = append(out, string(line[i:])...)
			break
		}

		if e.hlLang.commentB != "" && strings.HasPrefix(string(line[i:]), e.hlLang.commentB) {
			flush(hlComment)
			out = append(out, string(line[i:])...)
			break
		}

		if ch == '"' || ch == '\'' || ch == '`' {
			flush(hlString)
			out = append(out, byte(ch))
			i++
			for i < len(line) && line[i] != ch {
				if line[i] == '\\' && i+1 < len(line) {
					out = append(out, byte(line[i]), byte(line[i+1]))
					i += 2
				} else {
					out = append(out, byte(line[i]))
					i++
				}
			}
			if i < len(line) {
				out = append(out, byte(line[i]))
				i++
			}
			flush(hlDefault)
			continue
		}

		if ch >= '0' && ch <= '9' {
			flush(hlNumber)
			for i < len(line) && isDigit(line[i]) {
				out = append(out, byte(line[i]))
				i++
			}
			flush(hlDefault)
			continue
		}

		if isWordChar(ch) {
			start := i
			for i < len(line) && isWordChar(line[i]) {
				i++
			}
			word := string(line[start:i])
			if e.hlLang.keywords[word] {
				flush(hlKeyword)
			} else if e.hlLang.types[word] {
				flush(hlType)
			} else if e.hlLang.builtins[word] {
				flush(hlBuiltin)
			} else {
				flush(hlDefault)
			}
			out = append(out, word...)
			continue
		}

		out = append(out, byte(ch))
		i++
	}

	out = append(out, string(hlDefault)...)
	return out
}

func isWordChar(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
		r == '_' || r >= 0x80
}

func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}
