// Package wit (file: gen_go.go) assembles idiomatic Go bindings for a parsed
// WIT file. We produce:
//
//   - types.go — types (records → structs, variants → interface + cases,
//     aliases → type X = Y).
//   - <iface>.go — one per interface, exposing a Go interface that hosts
//     satisfy.
//   - <world>.go — one per world, aggregating imports and exposing guest
//     exports.
//
// The output style follows go/format defaults so callers can pipe
// through gofmt without diffs.
package wit

import (
	"fmt"
	"go/format"
)

// GenerateGo emits a map of relative-filename → file contents.
func GenerateGo(f *File, pkgName string) (map[string][]byte, error) {
	if err := validateFile(f); err != nil {
		return nil, err
	}
	if pkgName == "" {
		pkgName = "wasiojs"
	}
	out := map[string][]byte{}

	// Single types.go file. Even though types are spread across
	// interfaces in WIT, every interface in wasi-ojs imports the
	// `types` interface so we collapse them into one Go package.
	typesSrc, err := emitTypes(f, pkgName)
	if err != nil {
		return nil, err
	}
	out["types.go"] = typesSrc

	for _, iface := range f.Interfaces {
		if iface.Name == "types" {
			continue
		}
		src, err := emitInterface(iface, pkgName)
		if err != nil {
			return nil, err
		}
		out[iface.Name+".go"] = src
	}

	for _, w := range f.Worlds {
		src, err := emitWorld(w, pkgName)
		if err != nil {
			return nil, err
		}
		out[w.Name+".go"] = src
	}
	return out, nil
}

func goformat(src string) ([]byte, error) {
	out, err := format.Source([]byte(src))
	if err != nil {
		// Return unformatted source so the caller can see what went
		// wrong; this is rare and means the codegen has a bug.
		return []byte(src), fmt.Errorf("gofmt: %w", err)
	}
	return out, nil
}
