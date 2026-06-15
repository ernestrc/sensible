package browser

import (
	"os"
	"path/filepath"
	"testing"
)

func writeExec(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

func resetCache(t *testing.T) {
	t.Helper()
	selectedExec = ""
	selectedBrowser = nil
	t.Cleanup(func() {
		selectedExec = ""
		selectedBrowser = nil
	})
}

func TestFindBrowserSkipsMissingCandidates(t *testing.T) {
	resetCache(t)
	dir := t.TempDir()
	writeExec(t, dir, "firefox")
	t.Setenv("PATH", dir)

	b, err := findBrowser([]string{"open", "google-chrome-stable", "firefox", "chromium"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := b.GetPath(), filepath.Join(dir, "firefox"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFindBrowserNoneInstalled(t *testing.T) {
	resetCache(t)
	t.Setenv("PATH", t.TempDir())

	if _, err := findBrowser([]string{"open", "firefox"}); err == nil {
		t.Fatal("expected an error when no browser is installed")
	}
}
