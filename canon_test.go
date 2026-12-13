package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCanonicalizeSortsAndNormalizes(t *testing.T) {
	input := []byte(`{"b":1.2300e2,"a":{"z":-0.0,"y":1e-3},"list":[2.50,1]}`)
	want := `{"a":{"y":0.001,"z":0},"b":123,"list":[2.5,1]}`
	got, err := canonicalize(input)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("got %s want %s", got, want)
	}
}

func TestCanonicalizeRejectsMultipleValues(t *testing.T) {
	if _, err := canonicalize([]byte(`{} {}`)); err == nil {
		t.Fatal("expected error")
	}
}

func TestNormalizeNumber(t *testing.T) {
	inputs := []string{"1.0", "-0", "1e2", "1.2300e-2", "1000e-3", "0.000", "-2.500"}
	wants := []string{"1", "0", "100", "0.0123", "1", "0", "-2.5"}
	for i, input := range inputs {
		got, err := normalizeNumber(input)
		if err != nil {
			t.Fatalf("%s: %v", input, err)
		}
		if got != wants[i] {
			t.Fatalf("%s: got %s want %s", input, got, wants[i])
		}
	}
}

func TestNormalizeNumberRejectsBadInput(t *testing.T) {
	for _, input := range []string{"", "1e", "1e1001", "1."} {
		if _, err := normalizeNumber(input); err == nil {
			t.Fatalf("%q: expected error", input)
		}
	}
}

func TestRunWritesFile(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.json")
	out := filepath.Join(dir, "out.json")
	if err := os.WriteFile(in, []byte(`{"n":1.0}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{in, "--out", out}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(data)) != `{"n":1}` {
		t.Fatalf("got %q", data)
	}
}

func TestRunStdinToStdout(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-"}, strings.NewReader(`{"b":2,"a":1}`), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	if strings.TrimSpace(stdout.String()) != `{"a":1,"b":2}` {
		t.Fatalf("got %q", stdout.String())
	}
}

func TestParseArgsRejectsUnknownFlag(t *testing.T) {
	if _, _, _, err := parseArgs([]string{"--bad"}); err == nil {
		t.Fatal("expected error")
	}
}
