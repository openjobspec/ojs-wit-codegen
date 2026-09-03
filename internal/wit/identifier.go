package wit

import "strings"

func goIdent(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '-' || r == '_' })
	for i, p := range parts {
		if p == "" {
			continue
		}
		parts[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	id := strings.Join(parts, "")
	// Special-case: leading digit (impossible in WIT, but defensive).
	if id == "" {
		return "_"
	}
	return id
}

func goLowerIdent(s string) string {
	id := goIdent(s)
	if id == "" {
		return id
	}
	return strings.ToLower(id[:1]) + id[1:]
}
