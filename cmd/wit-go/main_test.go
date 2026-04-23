package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCLIWriteOutputGolden(t *testing.T) {
	out := t.TempDir()
	files := map[string][]byte{
		"worker.go": []byte("worker bytes"),
		"types.go":  []byte("types bytes"),
		"jobs.go":   []byte("jobs bytes"),
		"lease.go":  []byte("lease bytes"),
	}
	var stdout bytes.Buffer
	if err := writeGeneratedFiles(out, files, &stdout); err != nil {
		t.Fatal(err)
	}

	wantOutput := "wrote " + filepath.Join(out, "jobs.go") + "\n" +
		"wrote " + filepath.Join(out, "lease.go") + "\n" +
		"wrote " + filepath.Join(out, "types.go") + "\n" +
		"wrote " + filepath.Join(out, "worker.go") + "\n"
	if got := stdout.String(); got != wantOutput {
		t.Errorf("stdout = %q, want %q", got, wantOutput)
	}
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(want) {
			t.Errorf("%s bytes = %q, want %q", name, got, want)
		}
	}
}

func TestWriteGeneratedFilesReturnsFileErrorBeforeReportingSuccess(t *testing.T) {
	out := t.TempDir()
	if err := os.Mkdir(filepath.Join(out, "broken.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	err := writeGeneratedFiles(out, map[string][]byte{"broken.go": []byte("content")}, &stdout)
	if err == nil {
		t.Fatal("expected write error")
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
}

func TestWriteGeneratedFilesReturnsOutputError(t *testing.T) {
	wantErr := errors.New("stdout failed")
	out := t.TempDir()
	err := writeGeneratedFiles(out, map[string][]byte{"types.go": []byte("content")}, errorWriter{err: wantErr})
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}

type errorWriter struct {
	err error
}

func (w errorWriter) Write([]byte) (int, error) {
	return 0, w.err
}
