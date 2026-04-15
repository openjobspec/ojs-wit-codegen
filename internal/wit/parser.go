// Package wit is a minimal Wasm Interface Type parser scoped to the
// wasi-ojs 0.1.0 surface. See ../README.md for what's in/out of scope.
package wit

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
)

// File is the parsed top-level structure.
type File struct {
	Package    string
	Interfaces []*Interface
	Worlds     []*World
}

type Interface struct {
	Name   string
	Uses   []Use // `use types.{a, b}`
	Types  []TypeDecl
	Funcs  []Func
}

type World struct {
	Name    string
	Imports []string // imported interface names
	Exports []Func
}

type Use struct {
	From  string   // e.g. "types"
	Names []string // {a, b, c}
}

type TypeDecl struct {
	Name string
	// Exactly one of these is non-nil:
	Alias   *Type    // `type x = foo`
	Record  *Record  // `record { ... }`
	Variant *Variant // `variant { ... }`
}

type Record struct {
	Fields []Field
}

type Variant struct {
	Cases []VariantCase
}

type VariantCase struct {
	Name    string
	Payload *Type // optional
}

type Field struct {
	Name string
	Type Type
}

type Func struct {
	Name    string
	Params  []Param
	Returns *Type // nil = no return; for `result<...>` we still set this and Result fields
}

type Param struct {
	Name string
	Type Type
}

// Type represents a WIT type reference. Kind tells you which Args slot
// to inspect.
type Type struct {
	Kind     string // builtin, named, list, option, tuple, result
	Name     string // for builtin and named
	Inner    *Type  // list/option element
	Tuple    []Type
	OK       *Type // result OK
	Err      *Type // result Err; nil when result<_,...>
	HasOK    bool
	HasErr   bool
}

// Parse reads a WIT file from r.
func Parse(r io.Reader) (*File, error) {
	src, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	tokens, err := tokenize(string(src))
	if err != nil {
		return nil, err
	}
	p := &parser{tokens: tokens}
	return p.parseFile()
}

// ----- tokenizer -----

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
		case c == '/' && i+2 < len(src) && src[i+1] == '/' && src[i+2] == '/':
			// doc comment — treat as plain comment for now.
			for i < len(src) && src[i] != '\n' {
				i++
			}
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

// ----- parser -----

type parser struct {
	tokens []token
	pos    int
}

func (p *parser) peek() token        { return p.tokens[p.pos] }
func (p *parser) advance() token     { t := p.tokens[p.pos]; p.pos++; return t }
func (p *parser) atEOF() bool        { return p.peek().kind == "eof" }

func (p *parser) expect(kind, val string) (token, error) {
	t := p.peek()
	if t.kind != kind || (val != "" && t.val != val) {
		return token{}, fmt.Errorf("expected %s %q, got %s %q at line %d", kind, val, t.kind, t.val, t.line)
	}
	return p.advance(), nil
}

func (p *parser) parseFile() (*File, error) {
	f := &File{}
	for !p.atEOF() {
		t := p.peek()
		switch t.val {
		case "package":
			pkg, err := p.parsePackage()
			if err != nil {
				return nil, err
			}
			f.Package = pkg
		case "interface":
			i, err := p.parseInterface()
			if err != nil {
				return nil, err
			}
			f.Interfaces = append(f.Interfaces, i)
		case "world":
			w, err := p.parseWorld()
			if err != nil {
				return nil, err
			}
			f.Worlds = append(f.Worlds, w)
		default:
			return nil, fmt.Errorf("unexpected top-level token %q at line %d", t.val, t.line)
		}
	}
	return f, nil
}

func (p *parser) parsePackage() (string, error) {
	p.advance() // 'package'
	var name strings.Builder
	for {
		t := p.peek()
		if t.kind == "ident" {
			name.WriteString(t.val)
			p.advance()
		} else if t.val == ":" || t.val == "/" {
			name.WriteString(t.val)
			p.advance()
		} else if t.kind == "version" {
			name.WriteString("@")
			name.WriteString(t.val)
			p.advance()
		} else {
			break
		}
	}
	if _, err := p.expect("punct", ";"); err != nil {
		return "", err
	}
	return name.String(), nil
}

func (p *parser) parseInterface() (*Interface, error) {
	p.advance() // 'interface'
	nameTok, err := p.expect("ident", "")
	if err != nil {
		return nil, err
	}
	if _, err := p.expect("punct", "{"); err != nil {
		return nil, err
	}
	iface := &Interface{Name: nameTok.val}
	for p.peek().val != "}" {
		t := p.peek()
		switch t.val {
		case "use":
			u, err := p.parseUse()
			if err != nil {
				return nil, err
			}
			iface.Uses = append(iface.Uses, u)
		case "type":
			td, err := p.parseTypeAlias()
			if err != nil {
				return nil, err
			}
			iface.Types = append(iface.Types, td)
		case "record":
			td, err := p.parseRecord()
			if err != nil {
				return nil, err
			}
			iface.Types = append(iface.Types, td)
		case "variant":
			td, err := p.parseVariant()
			if err != nil {
				return nil, err
			}
			iface.Types = append(iface.Types, td)
		default:
			// assume function declaration
			fn, err := p.parseFunc()
			if err != nil {
				return nil, err
			}
			iface.Funcs = append(iface.Funcs, fn)
		}
	}
	p.advance() // '}'
	return iface, nil
}

func (p *parser) parseUse() (Use, error) {
	p.advance() // 'use'
	from, err := p.expect("ident", "")
	if err != nil {
		return Use{}, err
	}
	if _, err := p.expect("punct", "."); err != nil {
		return Use{}, err
	}
	if _, err := p.expect("punct", "{"); err != nil {
		return Use{}, err
	}
	var names []string
	for p.peek().val != "}" {
		n, err := p.expect("ident", "")
		if err != nil {
			return Use{}, err
		}
		names = append(names, n.val)
		if p.peek().val == "," {
			p.advance()
		}
	}
	p.advance() // '}'
	if _, err := p.expect("punct", ";"); err != nil {
		return Use{}, err
	}
	return Use{From: from.val, Names: names}, nil
}

func (p *parser) parseTypeAlias() (TypeDecl, error) {
	p.advance() // 'type'
	name, err := p.expect("ident", "")
	if err != nil {
		return TypeDecl{}, err
	}
	if _, err := p.expect("punct", "="); err != nil {
		return TypeDecl{}, err
	}
	t, err := p.parseType()
	if err != nil {
		return TypeDecl{}, err
	}
	if _, err := p.expect("punct", ";"); err != nil {
		return TypeDecl{}, err
	}
	return TypeDecl{Name: name.val, Alias: &t}, nil
}

func (p *parser) parseRecord() (TypeDecl, error) {
	p.advance() // 'record'
	name, err := p.expect("ident", "")
	if err != nil {
		return TypeDecl{}, err
	}
	if _, err := p.expect("punct", "{"); err != nil {
		return TypeDecl{}, err
	}
	r := &Record{}
	for p.peek().val != "}" {
		fname, err := p.expect("ident", "")
		if err != nil {
			return TypeDecl{}, err
		}
		if _, err := p.expect("punct", ":"); err != nil {
			return TypeDecl{}, err
		}
		ft, err := p.parseType()
		if err != nil {
			return TypeDecl{}, err
		}
		r.Fields = append(r.Fields, Field{Name: fname.val, Type: ft})
		if p.peek().val == "," {
			p.advance()
		}
	}
	p.advance() // '}'
	return TypeDecl{Name: name.val, Record: r}, nil
}

func (p *parser) parseVariant() (TypeDecl, error) {
	p.advance() // 'variant'
	name, err := p.expect("ident", "")
	if err != nil {
		return TypeDecl{}, err
	}
	if _, err := p.expect("punct", "{"); err != nil {
		return TypeDecl{}, err
	}
	v := &Variant{}
	for p.peek().val != "}" {
		cname, err := p.expect("ident", "")
		if err != nil {
			return TypeDecl{}, err
		}
		vc := VariantCase{Name: cname.val}
		if p.peek().val == "(" {
			p.advance()
			pt, err := p.parseType()
			if err != nil {
				return TypeDecl{}, err
			}
			if _, err := p.expect("punct", ")"); err != nil {
				return TypeDecl{}, err
			}
			vc.Payload = &pt
		}
		v.Cases = append(v.Cases, vc)
		if p.peek().val == "," {
			p.advance()
		}
	}
	p.advance() // '}'
	return TypeDecl{Name: name.val, Variant: v}, nil
}

func (p *parser) parseFunc() (Func, error) {
	name, err := p.expect("ident", "")
	if err != nil {
		return Func{}, err
	}
	if _, err := p.expect("punct", ":"); err != nil {
		return Func{}, err
	}
	if _, err := p.expect("ident", "func"); err != nil {
		return Func{}, err
	}
	if _, err := p.expect("punct", "("); err != nil {
		return Func{}, err
	}
	fn := Func{Name: name.val}
	for p.peek().val != ")" {
		pname, err := p.expect("ident", "")
		if err != nil {
			return Func{}, err
		}
		if _, err := p.expect("punct", ":"); err != nil {
			return Func{}, err
		}
		pt, err := p.parseType()
		if err != nil {
			return Func{}, err
		}
		fn.Params = append(fn.Params, Param{Name: pname.val, Type: pt})
		if p.peek().val == "," {
			p.advance()
		}
	}
	p.advance() // ')'
	if p.peek().val == "->" {
		p.advance()
		t, err := p.parseType()
		if err != nil {
			return Func{}, err
		}
		fn.Returns = &t
	}
	if _, err := p.expect("punct", ";"); err != nil {
		return Func{}, err
	}
	return fn, nil
}

func (p *parser) parseType() (Type, error) {
	t := p.peek()
	if t.kind != "ident" {
		return Type{}, fmt.Errorf("expected type at line %d, got %s %q", t.line, t.kind, t.val)
	}
	p.advance()
	switch t.val {
	case "list":
		if _, err := p.expect("punct", "<"); err != nil {
			return Type{}, err
		}
		inner, err := p.parseType()
		if err != nil {
			return Type{}, err
		}
		if _, err := p.expect("punct", ">"); err != nil {
			return Type{}, err
		}
		return Type{Kind: "list", Inner: &inner}, nil
	case "option":
		if _, err := p.expect("punct", "<"); err != nil {
			return Type{}, err
		}
		inner, err := p.parseType()
		if err != nil {
			return Type{}, err
		}
		if _, err := p.expect("punct", ">"); err != nil {
			return Type{}, err
		}
		return Type{Kind: "option", Inner: &inner}, nil
	case "tuple":
		if _, err := p.expect("punct", "<"); err != nil {
			return Type{}, err
		}
		var parts []Type
		for p.peek().val != ">" {
			pt, err := p.parseType()
			if err != nil {
				return Type{}, err
			}
			parts = append(parts, pt)
			if p.peek().val == "," {
				p.advance()
			}
		}
		p.advance() // '>'
		return Type{Kind: "tuple", Tuple: parts}, nil
	case "result":
		ret := Type{Kind: "result"}
		if p.peek().val != "<" {
			return ret, nil
		}
		p.advance()
		// result<_, E> | result<T, E> | result<T> | result<>
		if p.peek().val == "_" {
			p.advance()
			ret.HasOK = false
		} else {
			pt, err := p.parseType()
			if err != nil {
				return Type{}, err
			}
			ret.OK = &pt
			ret.HasOK = true
		}
		if p.peek().val == "," {
			p.advance()
			pt, err := p.parseType()
			if err != nil {
				return Type{}, err
			}
			ret.Err = &pt
			ret.HasErr = true
		}
		if _, err := p.expect("punct", ">"); err != nil {
			return Type{}, err
		}
		return ret, nil
	default:
		// Builtins or named types.
		if isBuiltin(t.val) {
			return Type{Kind: "builtin", Name: t.val}, nil
		}
		return Type{Kind: "named", Name: t.val}, nil
	}
}

func isBuiltin(s string) bool {
	switch s {
	case "string", "bool", "u8", "u16", "u32", "u64", "s8", "s16", "s32", "s64", "f32", "f64", "char":
		return true
	}
	return false
}

func (p *parser) parseWorld() (*World, error) {
	p.advance() // 'world'
	name, err := p.expect("ident", "")
	if err != nil {
		return nil, err
	}
	if _, err := p.expect("punct", "{"); err != nil {
		return nil, err
	}
	w := &World{Name: name.val}
	for p.peek().val != "}" {
		t := p.advance()
		switch t.val {
		case "import":
			imp, err := p.expect("ident", "")
			if err != nil {
				return nil, err
			}
			if _, err := p.expect("punct", ";"); err != nil {
				return nil, err
			}
			w.Imports = append(w.Imports, imp.val)
		case "export":
			// `export run: func() -> result<_, string>;`
			fnName, err := p.expect("ident", "")
			if err != nil {
				return nil, err
			}
			if _, err := p.expect("punct", ":"); err != nil {
				return nil, err
			}
			if _, err := p.expect("ident", "func"); err != nil {
				return nil, err
			}
			if _, err := p.expect("punct", "("); err != nil {
				return nil, err
			}
			fn := Func{Name: fnName.val}
			for p.peek().val != ")" {
				pname, err := p.expect("ident", "")
				if err != nil {
					return nil, err
				}
				if _, err := p.expect("punct", ":"); err != nil {
					return nil, err
				}
				pt, err := p.parseType()
				if err != nil {
					return nil, err
				}
				fn.Params = append(fn.Params, Param{Name: pname.val, Type: pt})
				if p.peek().val == "," {
					p.advance()
				}
			}
			p.advance() // ')'
			if p.peek().val == "->" {
				p.advance()
				rt, err := p.parseType()
				if err != nil {
					return nil, err
				}
				fn.Returns = &rt
			}
			if _, err := p.expect("punct", ";"); err != nil {
				return nil, err
			}
			w.Exports = append(w.Exports, fn)
		default:
			return nil, fmt.Errorf("unexpected token in world body: %q at line %d", t.val, t.line)
		}
	}
	p.advance() // '}'
	return w, nil
}

// ParseFile is a convenience wrapper.
func ParseFile(rd io.Reader) (*File, error) {
	br := bufio.NewReader(rd)
	return Parse(br)
}

// Compile-time guard: keep errors package imported even if unused above.
var _ = errors.New
