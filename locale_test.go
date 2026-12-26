package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalePriority(t *testing.T) {
	for _, tc := range []struct {
		all, messages, language, lang string
		native, want                  bool
	}{
		{"", "", "", "", false, false},
		{"", "", "", "", true, true},
		{"", "", "", "ja_JP.UTF-8", false, true},
		{"", "", "", "fr_FR", true, false},
		{"", "", "ja:en", "en_US", false, true},
		{"", "JA-jp", "en", "C", false, true},
		{"C.UTF-8", "ja", "ja", "ja", true, false},
		{"jargon", "", "", "", true, false},
	} {
		t.Setenv("LC_ALL", tc.all)
		t.Setenv("LC_MESSAGES", tc.messages)
		t.Setenv("LANGUAGE", tc.language)
		t.Setenv("LANG", tc.lang)
		if detectJapanese(func() bool { return tc.native }) != tc.want {
			t.Errorf("unexpected locale selection for %+v", tc)
		}
	}
}

func TestLocalizedCLI(t *testing.T) {
	if os.Getenv("BROWSER_SETTINGS_TEST_CHILD") == "1" {
		os.Args = os.Args[2:]
		main()
		return
	}
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "Preferences"), []byte("{}"), 0600))
	file := filepath.Join(dir, "sample.json")
	must(t, os.WriteFile(file, []byte(`{"version":1,"browser":"brave","settings":{"browser.show_home_button":true}}`), 0600))
	for _, tc := range []struct{ locale, help, preview, invalid string }{
		{"en_US.UTF-8", "Usage", "Preview only", "Invalid option"},
		{"ja_JP.UTF-8", "使い方", "プレビューのみ", "オプション"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			t.Setenv("BROWSER_SETTINGS_TEST_CHILD", "1")
			t.Setenv("LC_ALL", tc.locale)
			check := func(want string, fail bool, args ...string) {
				t.Helper()
				cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestLocalizedCLI$", "--"}, args...)...)
				output, err := cmd.CombinedOutput()
				if (err != nil) != fail || !strings.Contains(string(output), want) {
					t.Fatalf("%v: %v %s", args, err, output)
				}
			}
			check(tc.help, false, "--help")
			check(tc.preview, false, "import", "brave", file, "--profile", dir)
			check(tc.invalid, true, "import", "brave", file, "--bad")
		})
	}
}
