package wit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseUnterminatedConstructsReturnsContextualErrors(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "interface body",
			src:  "package x:y;\ninterface jobs {",
			want: `unterminated interface "jobs" body: expected "}" before EOF at line 2`,
		},
		{
			name: "use body",
			src:  "package x:y;\ninterface jobs { use types.{job-id,",
			want: `unterminated use declaration: expected "}" before EOF at line 2`,
		},
		{
			name: "use terminator",
			src:  "package x:y;\ninterface jobs { use types.{job-id}",
			want: `unterminated use declaration: expected ";" before EOF at line 2`,
		},
		{
			name: "record body",
			src:  "package x:y;\ninterface types { record job { id: string,",
			want: `unterminated record "job" body: expected "}" before EOF at line 2`,
		},
		{
			name: "variant body",
			src:  "package x:y;\ninterface types { variant state { ready,",
			want: `unterminated variant "state" body: expected "}" before EOF at line 2`,
		},
		{
			name: "function parameters",
			src:  "package x:y;\ninterface jobs { run: func(id: string,",
			want: `unterminated function "run" parameters: expected ")" before EOF at line 2`,
		},
		{
			name: "function return type",
			src:  "package x:y;\ninterface jobs { run: func() ->",
			want: `unterminated function "run" return type: expected type before EOF at line 2`,
		},
		{
			name: "function terminator",
			src:  "package x:y;\ninterface jobs { run: func()",
			want: `unterminated function "run": expected ";" before EOF at line 2`,
		},
		{
			name: "list element",
			src:  "package x:y;\ninterface types { type bytes = list<",
			want: `unterminated list type: expected element type before EOF at line 2`,
		},
		{
			name: "list close",
			src:  "package x:y;\ninterface types { type bytes = list<u8",
			want: `unterminated list type: expected ">" before EOF at line 2`,
		},
		{
			name: "option element",
			src:  "package x:y;\ninterface types { type maybe = option<",
			want: `unterminated option type: expected element type before EOF at line 2`,
		},
		{
			name: "tuple body",
			src:  "package x:y;\ninterface types { type pair = tuple<string,",
			want: `unterminated tuple type: expected ">" before EOF at line 2`,
		},
		{
			name: "result ok type",
			src:  "package x:y;\ninterface types { type outcome = result<",
			want: `unterminated result type: expected result type before EOF at line 2`,
		},
		{
			name: "result error type",
			src:  "package x:y;\ninterface types { type outcome = result<string,",
			want: `unterminated result type: expected error type before EOF at line 2`,
		},
		{
			name: "result close",
			src:  "package x:y;\ninterface types { type outcome = result<string",
			want: `unterminated result type: expected ">" before EOF at line 2`,
		},
		{
			name: "world body",
			src:  "package x:y;\nworld worker { import jobs;",
			want: `unterminated world "worker" body: expected "}" before EOF at line 2`,
		},
		{
			name: "world export parameters",
			src:  "package x:y;\nworld worker { export run: func(id: string,",
			want: `unterminated function "run" parameters: expected ")" before EOF at line 2`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(strings.NewReader(tt.src))
			if err == nil || err.Error() != tt.want {
				t.Fatalf("error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestParseEveryExhaustiveFixtureTruncationNeverPanics(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("testdata", "exhaustive.wit"))
	if err != nil {
		t.Fatal(err)
	}
	for end := range len(src) {
		parseWithoutPanic(t, src[:end])
	}
}

func FuzzParseMalformedNeverPanics(f *testing.F) {
	for _, src := range []string{
		"",
		"interface",
		"interface i {",
		"interface i { f: func(",
		"interface i { type x = tuple<",
		"world w { export f: func() -> result<_,",
		string([]byte{0xff, 0x00, '{'}),
	} {
		f.Add(src)
	}
	f.Fuzz(func(t *testing.T, src string) {
		parseWithoutPanic(t, []byte(src))
	})
}

func parseWithoutPanic(t testing.TB, src []byte) {
	t.Helper()
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("Parse(%q) panicked: %v", src, recovered)
		}
	}()
	_, _ = Parse(strings.NewReader(string(src)))
}
