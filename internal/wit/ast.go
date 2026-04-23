package wit

// File is the parsed top-level structure.
type File struct {
	Package    string
	Interfaces []*Interface
	Worlds     []*World
}

type Interface struct {
	Name  string
	Uses  []Use // `use types.{a, b}`
	Types []TypeDecl
	Funcs []Func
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
	Kind   string // builtin, named, list, option, tuple, result
	Name   string // for builtin and named
	Inner  *Type  // list/option element
	Tuple  []Type
	OK     *Type // result OK
	Err    *Type // result Err; nil when result<_,...>
	HasOK  bool
	HasErr bool
}
