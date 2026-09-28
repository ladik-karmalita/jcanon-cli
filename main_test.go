package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRunCanonicalizesFile(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "in.json")
	output := filepath.Join(dir, "out.json")
	if err := os.WriteFile(input, []byte(`{"b":2,"a":1.0}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{"--out", output, input}, bytes.NewReader(nil), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d, stderr %s", code, stderr.String())
	}
	got, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"a\": 1,\n  \"b\": 2\n}\n"
	if string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRunCheckMode(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--check"}, bytes.NewReader([]byte("{\"b\":2,\"a\":1}\n")), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	stdout.Reset()
	stderr.Reset()
	code = run([]string{"--check"}, bytes.NewReader([]byte("{\n  \"a\": 1,\n  \"b\": 2\n}\n")), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d, stderr %s", code, stderr.String())
	}
}

func TestRunRejectsInvalidJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(nil, bytes.NewReader([]byte("{")), &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}
