package wit

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestGenerateGoExhaustiveGoldenBytes(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("testdata", "exhaustive.wit"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := Parse(strings.NewReader(string(src)))
	if err != nil {
		t.Fatal(err)
	}
	files, err := GenerateGo(f, "exhaustive")
	if err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(filepath.Join("testdata", "golden"))
	if err != nil {
		t.Fatal(err)
	}
	var goldenNames []string
	for _, entry := range entries {
		if !entry.IsDir() {
			goldenNames = append(goldenNames, entry.Name())
		}
	}
	sort.Strings(goldenNames)
	if len(files) != len(goldenNames) {
		t.Fatalf("generated files = %d, golden files = %d", len(files), len(goldenNames))
	}
	for _, name := range goldenNames {
		want, err := os.ReadFile(filepath.Join("testdata", "golden", name))
		if err != nil {
			t.Fatal(err)
		}
		got, ok := files[name]
		if !ok {
			t.Errorf("missing generated file %q", name)
			continue
		}
		if string(got) != string(want) {
			t.Errorf("%s bytes changed\n--- got ---\n%s\n--- want ---\n%s", name, got, want)
		}
	}
}

func TestGenerateGoReturnsFormattingErrors(t *testing.T) {
	files, err := GenerateGo(&File{}, "invalid-package")
	if err == nil || !strings.Contains(err.Error(), "gofmt:") {
		t.Fatalf("GenerateGo() error = %v, want gofmt error", err)
	}
	if files != nil {
		t.Fatalf("GenerateGo() files = %#v, want nil", files)
	}
}
