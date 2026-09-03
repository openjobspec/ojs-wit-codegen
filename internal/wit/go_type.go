package wit

import (
	"fmt"
	"strings"
)

// goType maps a WIT type to a Go type string.
func goType(t Type) string {
	switch t.Kind {
	case "builtin":
		switch t.Name {
		case "string":
			return "string"
		case "bool":
			return "bool"
		case "u8", "u16", "u32", "u64":
			return "uint" + strings.TrimPrefix(t.Name, "u")
		case "s8", "s16", "s32", "s64":
			return "int" + strings.TrimPrefix(t.Name, "s")
		case "f32":
			return "float32"
		case "f64":
			return "float64"
		case "char":
			return "rune"
		default:
			return "any"
		}
	case "named":
		return goIdent(t.Name)
	case "list":
		return "[]" + goType(*t.Inner)
	case "option":
		// Option becomes pointer for nullable values.
		return "*" + goType(*t.Inner)
	case "tuple":
		// Anonymous tuple → struct{Field0, Field1, ...}; for the
		// wasi-ojs surface (`tuple<string, list<u8>>` and
		// `tuple<envelope, lease-token>`) we generate readable
		// names.
		var fields []string
		for i, p := range t.Tuple {
			fields = append(fields, fmt.Sprintf("F%d %s", i, goType(p)))
		}
		return "struct{ " + strings.Join(fields, "; ") + " }"
	case "result":
		// Bare `result` standing alone (not as func return) — rare;
		// fall back to error.
		return "error"
	}
	return "any"
}
