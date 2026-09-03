package wit

import "testing"

func TestTokenizeTreatsDocCommentsAsLineComments(t *testing.T) {
	src := "/// doc comment\n//// still a line comment\n// ordinary comment\n/** block comment */ package x:y;"
	got, err := tokenize(src)
	if err != nil {
		t.Fatal(err)
	}
	want := []token{
		{kind: "ident", val: "package", line: 4},
		{kind: "ident", val: "x", line: 4},
		{kind: "punct", val: ":", line: 4},
		{kind: "ident", val: "y", line: 4},
		{kind: "punct", val: ";", line: 4},
		{kind: "eof", line: 4},
	}
	if len(got) != len(want) {
		t.Fatalf("tokens = %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("token %d = %#v, want %#v", i, got[i], want[i])
		}
	}
}

func TestTokenizeDocCommentAtEOF(t *testing.T) {
	got, err := tokenize("/// doc comment")
	if err != nil {
		t.Fatal(err)
	}
	want := []token{{kind: "eof", line: 1}}
	if len(got) != len(want) || got[0] != want[0] {
		t.Fatalf("tokens = %#v, want %#v", got, want)
	}
}
