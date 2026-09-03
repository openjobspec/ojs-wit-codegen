package wit

import (
	"reflect"
	"strings"
	"testing"
)

func TestInterfaceAndWorldUseSameFunctionGrammar(t *testing.T) {
	signatures := []string{
		"ping: func();",
		"check: func(value: option<string>, flags: list<bool>) -> bool;",
		"work: func(input: tuple<string, u32>) -> result<u64, string>;",
		"fail: func() -> result<_, string>;",
	}
	for _, signature := range signatures {
		t.Run(signature, func(t *testing.T) {
			ifaceFile, err := Parse(strings.NewReader("package x:y; interface i { " + signature + " }"))
			if err != nil {
				t.Fatalf("parse interface function: %v", err)
			}
			worldFile, err := Parse(strings.NewReader("package x:y; world w { export " + signature + " }"))
			if err != nil {
				t.Fatalf("parse world export: %v", err)
			}
			if got, want := worldFile.Worlds[0].Exports[0], ifaceFile.Interfaces[0].Funcs[0]; !reflect.DeepEqual(got, want) {
				t.Errorf("world export = %#v, interface function = %#v", got, want)
			}
		})
	}
}

func TestInterfaceAndWorldFunctionErrorsRemainIdentical(t *testing.T) {
	tests := []struct {
		name      string
		signature string
		want      string
	}{
		{
			name:      "missing colon",
			signature: "f func();",
			want:      `expected punct ":", got ident "func" at line 1`,
		},
		{
			name:      "missing func keyword",
			signature: "f: nope();",
			want:      `expected ident "func", got ident "nope" at line 1`,
		},
		{
			name:      "missing parameter list",
			signature: "f: func value: string);",
			want:      `expected punct "(", got ident "value" at line 1`,
		},
		{
			name:      "missing parameter name",
			signature: "f: func(: string);",
			want:      `expected ident "", got punct ":" at line 1`,
		},
		{
			name:      "missing parameter colon",
			signature: "f: func(value string);",
			want:      `expected punct ":", got ident "string" at line 1`,
		},
		{
			name:      "invalid parameter type",
			signature: "f: func(value: 123);",
			want:      `expected type at line 1, got number "123"`,
		},
		{
			name:      "missing return arrow",
			signature: "f: func() string;",
			want:      `expected punct ";", got ident "string" at line 1`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inputs := []string{
				"package x:y; interface i { " + tt.signature + " }",
				"package x:y; world w { export " + tt.signature + " }",
			}
			for _, input := range inputs {
				_, err := Parse(strings.NewReader(input))
				if err == nil || err.Error() != tt.want {
					t.Errorf("Parse(%q) error = %v, want %q", input, err, tt.want)
				}
			}
		})
	}
}
