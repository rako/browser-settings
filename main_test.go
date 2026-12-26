package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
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
func closed(string) error { return nil }
func TestMigration(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "Preferences")
	file := filepath.Join(dir, "portable.json")
	must(t, os.WriteFile(src, []byte(`{"brave":{"tabs":{"vertical_tabs_enabled":true}},"download":{"prompt_for_download":true},"private":"secret"}`), 0600))
	export := []string{"export", "brave", file, "--profile", dir}
	must(t, run(export, closed))
	if bytes.Contains(read(t, file), []byte("secret")) || run(export, closed) == nil {
		t.Fatal("export")
	}
	for b := range browsers {
		t.Run(b, func(t *testing.T) {
			dst := t.TempDir()
			p := filepath.Join(dst, filename(b))
			old := []byte(`{"keep":9007199254740993}`)
			if b == "firefox" {
				old = []byte("// keep\r\nuser_pref(\"browser.download.useDownloadDir\", true);\r\n")
			}
			must(t, os.WriteFile(p, old, 0600))
			args := []string{"import", b, file, "--profile", dst}
			must(t, run(args, closed))
			args = append(args, "--apply")
			if run(args, func(string) error { return errors.New("running") }) == nil || !bytes.Equal(old, read(t, p)) {
				t.Fatal("preview or guard")
			}
			must(t, run(args, closed))
			must(t, run(args, closed))
			bak, err := filepath.Glob(p + ".*.bak")
			must(t, err)
			if len(bak) != 1 || !bytes.Equal(old, read(t, bak[0])) {
				t.Fatal("backup")
			}
			raw := read(t, p)
			if b == "firefox" {
				if string(raw) != "// keep\r\nuser_pref(\"browser.download.useDownloadDir\", false);\r\n" {
					t.Fatal(string(raw))
				}
			} else if !bytes.Contains(raw, []byte("9007199254740993")) {
				t.Fatal("precision")
			}
			got, _, err := transform(b, raw, nil)
			must(t, err)
			if string(got["download.prompt_for_download"]) != "true" || (got["brave.tabs.vertical_tabs_enabled"] != nil) != (b == "brave") {
				t.Fatal("mapping")
			}
		})
	}
}
func TestInvalid(t *testing.T) {
	for _, s := range []Settings{{"bad": json.RawMessage("true")}, {"download.prompt_for_download": json.RawMessage("1")}, {"intl.selected_languages": json.RawMessage(`"ja;bad"`)}} {
		if (Document{1, "brave", s}).validate() == nil {
			t.Fatal(s)
		}
	}
}
func TestConcurrent(t *testing.T) {
	p := filepath.Join(t.TempDir(), "Preferences")
	must(t, os.WriteFile(p, []byte("{}"), 0600))
	if save(p, nil, nil) == nil || string(read(t, p)) != "{}" {
		t.Fatal("concurrent update")
	}
}
func TestLocalBrave(t *testing.T) {
	if _, err := os.Stat("brave.json"); os.IsNotExist(err) {
		t.Skip("optional local export")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "Preferences")
	must(t, os.WriteFile(p, []byte("{}"), 0600))
	must(t, run([]string{"import", "brave", "brave.json", "--profile", dir, "--apply"}, closed))
	var doc Document
	must(t, json.Unmarshal(read(t, "brave.json"), &doc))
	got, _, err := transform("brave", read(t, p), nil)
	must(t, err)
	if !reflect.DeepEqual(got, doc.Settings) {
		t.Fatal("roundtrip")
	}
}
