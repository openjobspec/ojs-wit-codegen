package wit

import "testing"

func TestGenerateGoRejectsInvalidASTShapes(t *testing.T) {
	tests := []struct {
		name string
		file *File
		want string
	}{
		{
			name: "nil file",
			want: "invalid AST: file is nil",
		},
		{
			name: "nil interface",
			file: &File{Interfaces: []*Interface{nil}},
			want: "invalid AST: interfaces[0] is nil",
		},
		{
			name: "empty interface name",
			file: &File{Interfaces: []*Interface{{}}},
			want: "invalid AST: interfaces[0].name is empty",
		},
		{
			name: "nil world",
			file: &File{Worlds: []*World{nil}},
			want: "invalid AST: worlds[0] is nil",
		},
		{
			name: "empty type declaration",
			file: &File{Interfaces: []*Interface{{
				Name:  "types",
				Types: []TypeDecl{{Name: "bad"}},
			}}},
			want: "invalid AST: interfaces[0].types[0]: exactly one of alias, record, or variant must be set",
		},
		{
			name: "ambiguous type declaration",
			file: &File{Interfaces: []*Interface{{
				Name: "types",
				Types: []TypeDecl{{
					Name:    "bad",
					Alias:   &Type{Kind: "builtin", Name: "string"},
					Record:  &Record{},
					Variant: &Variant{},
				}},
			}}},
			want: "invalid AST: interfaces[0].types[0]: exactly one of alias, record, or variant must be set",
		},
		{
			name: "unknown type kind",
			file: aliasFile(Type{Kind: "future"}),
			want: `invalid AST: interfaces[0].types[0].alias: unknown type kind "future"`,
		},
		{
			name: "unsupported builtin",
			file: aliasFile(Type{Kind: "builtin", Name: "future"}),
			want: `invalid AST: interfaces[0].types[0].alias: unsupported builtin type "future"`,
		},
		{
			name: "named type without name",
			file: aliasFile(Type{Kind: "named"}),
			want: "invalid AST: interfaces[0].types[0].alias: named type requires name",
		},
		{
			name: "list without inner",
			file: aliasFile(Type{Kind: "list"}),
			want: "invalid AST: interfaces[0].types[0].alias: list type requires inner",
		},
		{
			name: "option with incompatible field",
			file: aliasFile(Type{
				Kind:  "option",
				Name:  "bad",
				Inner: &Type{Kind: "builtin", Name: "string"},
			}),
			want: "invalid AST: interfaces[0].types[0].alias: option type has incompatible fields",
		},
		{
			name: "tuple with incompatible field",
			file: aliasFile(Type{Kind: "tuple", Name: "bad"}),
			want: "invalid AST: interfaces[0].types[0].alias: tuple type has incompatible fields",
		},
		{
			name: "result ok mismatch",
			file: functionReturnFile(Type{Kind: "result", HasOK: true}),
			want: "invalid AST: interfaces[0].funcs[0].returns: result HasOK does not match OK",
		},
		{
			name: "result error mismatch",
			file: functionReturnFile(Type{
				Kind: "result",
				Err:  &Type{Kind: "builtin", Name: "string"},
			}),
			want: "invalid AST: interfaces[0].funcs[0].returns: result HasErr does not match Err",
		},
		{
			name: "recursive type",
			file: recursiveAliasFile(),
			want: "invalid AST: interfaces[0].types[0].alias.inner: type contains a cycle",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for range 3 {
				files, err := GenerateGo(tt.file, "testpkg")
				if err == nil || err.Error() != tt.want {
					t.Fatalf("GenerateGo() error = %v, want %q", err, tt.want)
				}
				if files != nil {
					t.Fatalf("GenerateGo() files = %#v, want nil", files)
				}
			}
		})
	}
}

func TestTypeValidatorMemoizesSharedSubtreeDAG(t *testing.T) {
	const depth = 128

	root := &Type{Kind: "builtin", Name: "string"}
	for range depth {
		root = &Type{
			Kind:   "result",
			OK:     root,
			Err:    root,
			HasOK:  true,
			HasErr: true,
		}
	}

	validator := newTypeValidator()
	if err := validator.validateType("root", root); err != nil {
		t.Fatalf("validateType() error = %v", err)
	}
	if want := depth + 1; validator.visits != want {
		t.Fatalf("validateType() visits = %d, want %d", validator.visits, want)
	}
	if want := depth + 1; len(validator.states) != want {
		t.Fatalf("validateType() cached states = %d, want %d", len(validator.states), want)
	}
	for typ, state := range validator.states {
		if state != typeValidated {
			t.Fatalf("validateType() state for %p = %v, want validated", typ, state)
		}
	}
}

func TestTypeValidatorStillDetectsCycles(t *testing.T) {
	list := &Type{Kind: "list"}
	option := &Type{Kind: "option"}
	list.Inner = option
	option.Inner = list

	validator := newTypeValidator()
	err := validator.validateType("root", list)
	const want = "invalid AST: root.inner.inner: type contains a cycle"
	if err == nil || err.Error() != want {
		t.Fatalf("validateType() error = %v, want %q", err, want)
	}
	if len(validator.states) != 0 {
		t.Fatalf("validateType() retained %d states after error, want 0", len(validator.states))
	}
}

func aliasFile(alias Type) *File {
	return &File{Interfaces: []*Interface{{
		Name: "types",
		Types: []TypeDecl{{
			Name:  "alias",
			Alias: &alias,
		}},
	}}}
}

func functionReturnFile(returns Type) *File {
	return &File{Interfaces: []*Interface{{
		Name:  "functions",
		Funcs: []Func{{Name: "run", Returns: &returns}},
	}}}
}

func recursiveAliasFile() *File {
	alias := &Type{Kind: "list"}
	alias.Inner = alias
	return &File{Interfaces: []*Interface{{
		Name: "types",
		Types: []TypeDecl{{
			Name:  "alias",
			Alias: alias,
		}},
	}}}
}
