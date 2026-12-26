package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	must(t, err)
	return data
}
func TestExport(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "Preferences")
	file := filepath.Join(dir, "portable.json")
	must(t, os.WriteFile(src, []byte(`{"brave":{"tabs":{"vertical_tabs_enabled":true}},"download":{"prompt_for_download":true},"private":"secret"}`), 0600))
	export := []string{"export", "brave", file, "--profile", dir}
	must(t, run(export))
	if bytes.Contains(read(t, file), []byte("secret")) || run(export) == nil {
		t.Fatal("export")
	}
}
func TestInvalid(t *testing.T) {
	for _, s := range []Settings{{"bad": json.RawMessage("true")}, {"download.prompt_for_download": json.RawMessage("1")}, {"intl.selected_languages": json.RawMessage(`"ja;bad"`)}} {
		if (Document{1, "brave", s}).validate() == nil {
			t.Fatal(s)
		}
	}
}
