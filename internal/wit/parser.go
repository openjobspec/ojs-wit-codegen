// Package wit is a minimal Wasm Interface Type parser scoped to the
// wasi-ojs 0.1.0 surface. See ../README.md for what's in/out of scope.
package wit

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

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

// ----- parser -----

type parser struct {
	tokens []token
	pos    int
}

func (p *parser) peek() token {
	if len(p.tokens) == 0 {
		return token{kind: "eof", line: 1}
	}
	if p.pos >= len(p.tokens) {
		return p.tokens[len(p.tokens)-1]
	}
	return p.tokens[p.pos]
}

func (p *parser) advance() token {
	t := p.peek()
	if p.pos < len(p.tokens)-1 {
		p.pos++
	}
	return t
}

func (p *parser) atEOF() bool { return p.peek().kind == "eof" }

func (p *parser) eofError(context, expectation string) error {
	return fmt.Errorf("unterminated %s: expected %s before EOF at line %d", context, expectation, p.peek().line)
}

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
	if p.atEOF() {
		return "", p.eofError("package declaration", `";"`)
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
	if p.atEOF() {
		return nil, p.eofError(fmt.Sprintf("interface %q declaration", nameTok.val), `"{"`)
	}
	if _, err := p.expect("punct", "{"); err != nil {
		return nil, err
	}
	iface := &Interface{Name: nameTok.val}
	for p.peek().val != "}" {
		if p.atEOF() {
			return nil, p.eofError(fmt.Sprintf("interface %q body", iface.Name), `"}"`)
		}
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
		if p.atEOF() {
			return Use{}, p.eofError("use declaration", `"}"`)
		}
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
	if p.atEOF() {
		return Use{}, p.eofError("use declaration", `";"`)
	}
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
	if p.atEOF() {
		return TypeDecl{}, p.eofError(fmt.Sprintf("type alias %q", name.val), `"="`)
	}
	if _, err := p.expect("punct", "="); err != nil {
		return TypeDecl{}, err
	}
	t, err := p.parseType()
	if err != nil {
		return TypeDecl{}, err
	}
	if p.atEOF() {
		return TypeDecl{}, p.eofError(fmt.Sprintf("type alias %q", name.val), `";"`)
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
	if p.atEOF() {
		return TypeDecl{}, p.eofError(fmt.Sprintf("record %q declaration", name.val), `"{"`)
	}
	if _, err := p.expect("punct", "{"); err != nil {
		return TypeDecl{}, err
	}
	r := &Record{}
	for p.peek().val != "}" {
		if p.atEOF() {
			return TypeDecl{}, p.eofError(fmt.Sprintf("record %q body", name.val), `"}"`)
		}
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
	if p.atEOF() {
		return TypeDecl{}, p.eofError(fmt.Sprintf("variant %q declaration", name.val), `"{"`)
	}
	if _, err := p.expect("punct", "{"); err != nil {
		return TypeDecl{}, err
	}
	v := &Variant{}
	for p.peek().val != "}" {
		if p.atEOF() {
			return TypeDecl{}, p.eofError(fmt.Sprintf("variant %q body", name.val), `"}"`)
		}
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
	if p.atEOF() {
		return Func{}, p.eofError(fmt.Sprintf("function %q", name.val), `"("`)
	}
	if _, err := p.expect("punct", "("); err != nil {
		return Func{}, err
	}
	fn := Func{Name: name.val}
	for p.peek().val != ")" {
		if p.atEOF() {
			return Func{}, p.eofError(fmt.Sprintf("function %q parameters", fn.Name), `")"`)
		}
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
		if p.atEOF() {
			return Func{}, p.eofError(fmt.Sprintf("function %q return type", fn.Name), "type")
		}
		t, err := p.parseType()
		if err != nil {
			return Func{}, err
		}
		fn.Returns = &t
	}
	if p.atEOF() {
		return Func{}, p.eofError(fmt.Sprintf("function %q", fn.Name), `";"`)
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
		if p.atEOF() {
			return Type{}, p.eofError("list type", "element type")
		}
		inner, err := p.parseType()
		if err != nil {
			return Type{}, err
		}
		if p.atEOF() {
			return Type{}, p.eofError("list type", `">"`)
		}
		if _, err := p.expect("punct", ">"); err != nil {
			return Type{}, err
		}
		return Type{Kind: "list", Inner: &inner}, nil
	case "option":
		if _, err := p.expect("punct", "<"); err != nil {
			return Type{}, err
		}
		if p.atEOF() {
			return Type{}, p.eofError("option type", "element type")
		}
		inner, err := p.parseType()
		if err != nil {
			return Type{}, err
		}
		if p.atEOF() {
			return Type{}, p.eofError("option type", `">"`)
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
			if p.atEOF() {
				return Type{}, p.eofError("tuple type", `">"`)
			}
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
		if p.atEOF() {
			return Type{}, p.eofError("result type", "result type")
		}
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
			if p.atEOF() {
				return Type{}, p.eofError("result type", "error type")
			}
			pt, err := p.parseType()
			if err != nil {
				return Type{}, err
			}
			ret.Err = &pt
			ret.HasErr = true
		}
		if p.atEOF() {
			return Type{}, p.eofError("result type", `">"`)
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
	if p.atEOF() {
		return nil, p.eofError(fmt.Sprintf("world %q declaration", name.val), `"{"`)
	}
	if _, err := p.expect("punct", "{"); err != nil {
		return nil, err
	}
	w := &World{Name: name.val}
	for p.peek().val != "}" {
		if p.atEOF() {
			return nil, p.eofError(fmt.Sprintf("world %q body", w.Name), `"}"`)
		}
		t := p.advance()
		switch t.val {
		case "import":
			if p.atEOF() {
				return nil, p.eofError(fmt.Sprintf("world %q import", w.Name), "interface name")
			}
			imp, err := p.expect("ident", "")
			if err != nil {
				return nil, err
			}
			if p.atEOF() {
				return nil, p.eofError(fmt.Sprintf("world %q import", w.Name), `";"`)
			}
			if _, err := p.expect("punct", ";"); err != nil {
				return nil, err
			}
			w.Imports = append(w.Imports, imp.val)
		case "export":
			fn, err := p.parseFunc()
			if err != nil {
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
