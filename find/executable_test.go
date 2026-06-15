package find

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func writeExec(t *testing.T, dir, name string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write %s: %v", p, err)
	}
	return p
}

func TestExecutableReadsPathAtCallTime(t *testing.T) {
	dir := t.TempDir()
	want := writeExec(t, dir, "mybrowser")

	t.Setenv("PATH", "/nonexistent-"+t.Name())
	if _, err := Executable("mybrowser"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound with empty PATH, got %v", err)
	}

	t.Setenv("PATH", dir)
	got, err := Executable("mybrowser")
	if err != nil {
		t.Fatalf("unexpected error after PATH update: %v", err)
	}
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestExecutableNotFoundIsErrNotFound(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := Executable("definitely-missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestExecutableEmptyName(t *testing.T) {
	if _, err := Executable(""); err == nil {
		t.Fatal("expected error for empty name")
	}
}
