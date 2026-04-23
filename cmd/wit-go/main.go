// Command wit-go reads a WIT file and emits Go bindings.
//
//	wit-go -in spec/wit/wasi-ojs-0.1.0.wit -out out -package wasiojs
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"github.com/openjobspec/ojs-wit-codegen/internal/wit"
)

func main() {
	in := flag.String("in", "", "WIT input file (required)")
	out := flag.String("out", "", "output directory (required)")
	pkg := flag.String("package", "wasiojs", "Go package name")
	flag.Parse()
	if *in == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "usage: wit-go -in path.wit -out dir [-package wasiojs]")
		os.Exit(2)
	}
	f, err := os.Open(*in)
	if err != nil {
		die(err)
	}
	defer f.Close()
	parsed, err := wit.ParseFile(f)
	if err != nil {
		die(err)
	}
	files, err := wit.GenerateGo(parsed, *pkg)
	if err != nil {
		die(err)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		die(err)
	}
	if err := writeGeneratedFiles(*out, files, os.Stdout); err != nil {
		die(err)
	}
}

func writeGeneratedFiles(out string, files map[string][]byte, stdout io.Writer) error {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		src := files[name]
		path := filepath.Join(out, name)
		if err := os.WriteFile(path, src, 0o644); err != nil {
			return err
		}
		if _, err := fmt.Fprintln(stdout, "wrote", path); err != nil {
			return err
		}
	}
	return nil
}

func die(err error) {
	fmt.Fprintln(os.Stderr, "wit-go:", err)
	os.Exit(1)
}
