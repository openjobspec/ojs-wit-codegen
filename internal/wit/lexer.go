package wit

import (
	"fmt"
	"strings"
	"unicode"
)

type token struct {
	kind string // ident, punct, number, eof
	val  string
	line int
}

func tokenize(src string) ([]token, error) {
	var out []token
	line := 1
	i := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == '\n':
			line++
			i++
		case unicode.IsSpace(rune(c)):
			i++
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			// line comment to EOL
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			// block comment
			j := strings.Index(src[i+2:], "*/")
			if j < 0 {
				return nil, fmt.Errorf("unterminated block comment at line %d", line)
			}
			block := src[i : i+2+j+2]
			line += strings.Count(block, "\n")
			i += 2 + j + 2
		case c == '"':
			// string literal — only used in package decl version tags;
			// we don't surface them.
			j := strings.IndexByte(src[i+1:], '"')
			if j < 0 {
				return nil, fmt.Errorf("unterminated string at line %d", line)
			}
			out = append(out, token{kind: "str", val: src[i+1 : i+1+j], line: line})
			i += j + 2
		case isIdentStart(rune(c)):
			j := i
			for j < len(src) {
				r := rune(src[j])
				// Hyphens are part of kebab-case idents EXCEPT when
				// they form '->' (function-return arrow).
				if r == '-' {
					if j+1 < len(src) && src[j+1] == '>' {
						break
					}
					if j == i {
						break // bare leading hyphen is not an ident start
					}
					j++
					continue
				}
				if !isIdentCont(r) {
					break
				}
				j++
			}
			if j == i {
				return nil, fmt.Errorf("zero-length ident at line %d", line)
			}
			out = append(out, token{kind: "ident", val: src[i:j], line: line})
			i = j
		case strings.ContainsRune("(){}[]<>:;,.=->", rune(c)):
			// handle '->' as one token
			if c == '-' && i+1 < len(src) && src[i+1] == '>' {
				out = append(out, token{kind: "punct", val: "->", line: line})
				i += 2
			} else {
				out = append(out, token{kind: "punct", val: string(c), line: line})
				i++
			}
		case c >= '0' && c <= '9':
			j := i
			for j < len(src) && (src[j] >= '0' && src[j] <= '9' || src[j] == '.') {
				j++
			}
			out = append(out, token{kind: "number", val: src[i:j], line: line})
			i = j
		case c == '@':
			// version tag: @0.1.0 — slurp until ';' or whitespace.
			j := i + 1
			for j < len(src) && !unicode.IsSpace(rune(src[j])) && src[j] != ';' {
				j++
			}
			out = append(out, token{kind: "version", val: src[i+1 : j], line: line})
			i = j
		default:
			return nil, fmt.Errorf("unexpected char %q at line %d", c, line)
		}
	}
	out = append(out, token{kind: "eof", line: line})
	return out, nil
}

func isIdentStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentCont(r rune) bool {
	return r == '_' || r == '-' || unicode.IsLetter(r) || unicode.IsDigit(r)
}
