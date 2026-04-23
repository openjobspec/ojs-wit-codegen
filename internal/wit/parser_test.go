package wit

import (
	"crypto/sha256"
	"encoding/hex"
	"go/format"
	"strings"
	"testing"
)

const wasiOJS = `// comment
package wasi:ojs@0.1.0;

interface types {
    type job-id = string;
    type lease-token = string;
    type unix-seconds = u64;

    record envelope {
        id: job-id,
        kind: string,
        args: list<u8>,
        attempt: u32,
        deadline: option<unix-seconds>,
    }

    variant job-error {
        retryable(string),
        discarded(string),
        invalid-input(string),
    }

    variant host-error {
        lease-expired,
        lease-not-found,
        not-authorized,
        backend-unavailable(string),
    }
}

interface lease {
    use types.{job-id, lease-token, unix-seconds, host-error};

    heartbeat: func(token: lease-token, extra-seconds: u32) -> result<unix-seconds, host-error>;
    release: func(token: lease-token) -> result<_, host-error>;
}

interface jobs {
    use types.{envelope, job-id, lease-token, host-error};

    fetch: func(queue: string, wait-seconds: u32) -> result<option<tuple<envelope, lease-token>>, host-error>;
    enqueue: func(queue: string, kind: string, args: list<u8>) -> result<job-id, host-error>;
}

world worker {
    import lease;
    import jobs;
    export run: func() -> result<_, string>;
}
`

func TestParseAndGenerateEndToEnd(t *testing.T) {
	f, err := Parse(strings.NewReader(wasiOJS))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if f.Package != "wasi:ojs@0.1.0" {
		t.Errorf("package = %q", f.Package)
	}
	if len(f.Interfaces) != 3 {
		t.Errorf("interfaces = %d, want 3", len(f.Interfaces))
	}
	if len(f.Worlds) != 1 || f.Worlds[0].Name != "worker" {
		t.Errorf("worlds = %+v", f.Worlds)
	}

	files, err := GenerateGo(f, "wasiojs")
	if err != nil {
		t.Fatalf("gen: %v", err)
	}
	for name, src := range files {
		if _, err := format.Source(src); err != nil {
			t.Errorf("file %s does not parse as Go: %v\n---\n%s", name, err, src)
		}
	}
	for _, want := range []string{"types.go", "lease.go", "jobs.go", "worker.go"} {
		if _, ok := files[want]; !ok {
			t.Errorf("missing generated file %q", want)
		}
	}
}

func TestKebabIdentRetainedAcrossArrow(t *testing.T) {
	src := `package x:y;
interface i {
    foo: func(a: lease-token) -> result<unix-seconds, host-error>;
}`
	f, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Interfaces) != 1 {
		t.Fatal("expected 1 iface")
	}
	if len(f.Interfaces[0].Funcs) != 1 {
		t.Fatal("expected 1 func")
	}
	fn := f.Interfaces[0].Funcs[0]
	if len(fn.Params) != 1 || fn.Params[0].Type.Name != "lease-token" {
		t.Errorf("param type = %+v", fn.Params)
	}
	if fn.Returns == nil || fn.Returns.Kind != "result" {
		t.Errorf("returns = %+v", fn.Returns)
	}
}

func TestVariantWithoutPayload(t *testing.T) {
	src := `package x:y;
interface i {
    variant flag {
        on,
        off,
    }
}`
	f, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	td := f.Interfaces[0].Types[0]
	if td.Variant == nil || len(td.Variant.Cases) != 2 {
		t.Fatalf("variant cases = %+v", td.Variant)
	}
	for _, c := range td.Variant.Cases {
		if c.Payload != nil {
			t.Errorf("case %s should have no payload", c.Name)
		}
	}
}

func TestResultUnderscoreOK(t *testing.T) {
	src := `package x:y;
interface i {
    f: func() -> result<_, string>;
}`
	f, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	r := f.Interfaces[0].Funcs[0].Returns
	if r == nil || r.Kind != "result" || r.HasOK || !r.HasErr {
		t.Errorf("returns = %+v", r)
	}
}

func TestRejectsBadType(t *testing.T) {
	src := `package x:y;
interface i {
    f: func() -> 12345;
}`
	if _, err := Parse(strings.NewReader(src)); err == nil {
		t.Error("expected parse error on number where type expected")
	}
}

func TestGoIdent(t *testing.T) {
	cases := map[string]string{
		"unix-seconds":    "UnixSeconds",
		"job-id":          "JobId",
		"lease-not-found": "LeaseNotFound",
		"x":               "X",
		"a_b_c":           "ABC",
	}
	for in, want := range cases {
		if got := goIdent(in); got != want {
			t.Errorf("goIdent(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGenerateProducesValidGo(t *testing.T) {
	f, err := Parse(strings.NewReader(wasiOJS))
	if err != nil {
		t.Fatal(err)
	}
	files, err := GenerateGo(f, "wasiojs")
	if err != nil {
		t.Fatal(err)
	}
	for name, src := range files {
		// gofmt round-trip: if the file was already formatted, the
		// re-formatted output is identical.
		out, err := format.Source(src)
		if err != nil {
			t.Errorf("%s did not parse: %v", name, err)
			continue
		}
		if string(out) != string(src) {
			t.Errorf("%s not gofmt-stable", name)
		}
	}
}

func TestTokenizeCharacterization(t *testing.T) {
	src := "// line\n/* block\ncomment */ package wasi:ojs@0.1.0;"
	got, err := tokenize(src)
	if err != nil {
		t.Fatal(err)
	}
	want := []token{
		{kind: "ident", val: "package", line: 3},
		{kind: "ident", val: "wasi", line: 3},
		{kind: "punct", val: ":", line: 3},
		{kind: "ident", val: "ojs", line: 3},
		{kind: "version", val: "0.1.0", line: 3},
		{kind: "punct", val: ";", line: 3},
		{kind: "eof", line: 3},
	}
	if len(got) != len(want) {
		t.Fatalf("tokens = %#v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("token %d = %#v, want %#v", i, got[i], want[i])
		}
	}
}

func TestTokenizeErrorCharacterization(t *testing.T) {
	tests := map[string]struct {
		src  string
		want string
	}{
		"unexpected character": {
			src:  "#",
			want: `unexpected char '#' at line 1`,
		},
		"unterminated block comment": {
			src:  "/*\n",
			want: "unterminated block comment at line 1",
		},
		"unterminated string": {
			src:  "\"value",
			want: "unterminated string at line 1",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := tokenize(tt.src)
			if err == nil || err.Error() != tt.want {
				t.Fatalf("error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestGenerateGoBytesCharacterization(t *testing.T) {
	f, err := Parse(strings.NewReader(wasiOJS))
	if err != nil {
		t.Fatal(err)
	}
	files, err := GenerateGo(f, "wasiojs")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"jobs.go":   "8e5227ce5f8b8eead9a7fc6f2e879c728cc454dd21fe9634dbeb2e811c07fd6d",
		"lease.go":  "d5909ba2d1318a2590ecfb13ddf8ccef2b9456cabe1cc129d4ba36c77f858add",
		"types.go":  "a35c543ecf1aea078424dc1d48d702b5f8e5f130a4ab2a098a182f2060b1cd0f",
		"worker.go": "a2cf105d93f74456a44ae7c903d6edeca16092b2aedcab3e3a9d77861e9c3954",
	}
	if len(files) != len(want) {
		t.Fatalf("generated files = %d, want %d", len(files), len(want))
	}
	for name, wantSum := range want {
		src, ok := files[name]
		if !ok {
			t.Errorf("missing generated file %q", name)
			continue
		}
		sum := sha256.Sum256(src)
		if got := hex.EncodeToString(sum[:]); got != wantSum {
			t.Errorf("%s digest = %s, want %s", name, got, wantSum)
		}
	}
}
