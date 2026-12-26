package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func profiles(b string) ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	info := browsers[b]
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		dir = filepath.Join(home, ".config")
	}
	dir = filepath.Join(dir, info.linux)
	if b == "firefox" {
		dir = filepath.Join(home, ".mozilla/firefox")
	}
	switch runtime.GOOS {
	case "windows":
		dir = filepath.Join(os.Getenv("LOCALAPPDATA"), info.desktop, "User Data")
		if b == "firefox" {
			dir = filepath.Join(os.Getenv("APPDATA"), "Mozilla/Firefox/Profiles")
		}
	case "darwin":
		dir = filepath.Join(home, "Library/Application Support", info.desktop)
		if b == "firefox" {
			dir = filepath.Join(dir, "Profiles")
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "Guest Profile" || e.Name() == "System Profile" {
			continue
		}
		p := filepath.Join(dir, e.Name())
		if st, err := os.Stat(filepath.Join(p, filename(b))); err == nil && st.Mode().IsRegular() {
			paths = append(paths, p)
		}
	}
	return paths, nil
}
func filename(b string) string {
	if b == "firefox" {
		return "prefs.js"
	}
	return "Preferences"
}

func write(f *os.File, raw []byte) error {
	_, err := f.Write(raw)
	if err == nil {
		err = f.Sync()
	}
	return errors.Join(err, f.Close())
}
func save(path string, old, data []byte) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New(msg("Only regular files can be updated.", "通常ファイルのみ更新できます"))
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".browser-settings-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err = write(tmp, data); err != nil {
		return err
	}
	backup, err := os.CreateTemp(dir, filepath.Base(path)+".*.bak")
	if err != nil {
		return err
	}
	if err = write(backup, old); err != nil {
		return err
	}
	fmt.Println(msg("Backup", "バックアップ"), backup.Name())
	now, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(now, old) {
		return errors.New(msg("Settings changed during the operation.", "処理中に設定が変更されました"))
	}
	return os.Rename(tmp.Name(), path)
}
func checkClosed(b string) error {
	names, err := processes()
	if err != nil {
		return err
	}
	for _, name := range names {
		name = strings.TrimSuffix(strings.ToLower(filepath.Base(strings.TrimSpace(name))), ".exe")
		for _, target := range browsers[b].processes {
			if strings.EqualFold(name, target) {
				return fmt.Errorf(msg("Quit %s completely before applying changes.", "%s を完全に終了してください"), b)
			}
		}
	}
	return nil
}

func run(args []string, guard func(string) error) error {
	if len(args) < 2 {
		return errors.New(usage())
	}
	op, b := args[0], args[1]
	if _, ok := browsers[b]; !ok {
		return errors.New(usage())
	}
	if op == "list" && len(args) == 2 {
		paths, err := profiles(b)
		if err != nil {
			return err
		}
		for _, p := range paths {
			fmt.Println(p)
		}
		return nil
	}
	if len(args) < 3 || (op != "export" && op != "import") {
		return errors.New(usage())
	}
	flags := flag.NewFlagSet(op, flag.ContinueOnError)
	dir := flags.String("profile", "", msg("Profile directory", "プロファイルのディレクトリ"))
	apply := flags.Bool("apply", false, msg("Save changes", "変更を保存"))
	flags.SetOutput(io.Discard)
	if err := flags.Parse(args[3:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Println(usage())
			return nil
		}
		return fmt.Errorf("%s\n%s", msg("Invalid option or missing value.", "オプションまたは指定した値が不正です。"), usage())
	}
	if flags.NArg() != 0 || (*apply && op != "import") {
		return errors.New(usage())
	}
	if *dir == "" {
		paths, err := profiles(b)
		if err != nil {
			return err
		}
		if len(paths) != 1 {
			return errors.New(msg("Run list and select a profile with --profile.", "listで確認して --profile を指定してください"))
		}
		*dir = paths[0]
	}
	path := filepath.Join(*dir, filename(b))
	fmt.Println(msg("Profile file", "対象"), path)
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	current, _, err := transform(b, raw, nil)
	if err != nil {
		return err
	}
	if op == "export" {
		doc := Document{1, b, current}
		if err = doc.validate(); err != nil {
			return err
		}
		data, err := json.MarshalIndent(doc, "", "  ")
		if err != nil {
			return err
		}
		f, err := os.OpenFile(args[2], os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		if err = write(f, append(data, '\n')); err != nil {
			return err
		}
		fmt.Printf(msg("Settings exported to %[2]s: %[1]d\n", "%d 項目を保存 %s\n"), len(current), args[2])
		return nil
	}
	file, err := os.Open(args[2])
	if err != nil {
		return err
	}
	defer file.Close()
	var doc Document
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&doc); err != nil {
		return err
	}
	if decoder.Decode(new(any)) != io.EOF {
		return errors.New(msg("Unexpected data after the JSON document.", "JSON末尾が不正です"))
	}
	if err = doc.validate(); err != nil {
		return err
	}
	changes := Settings{}
	for _, k := range keys(doc.Settings) {
		v := doc.Settings[k]
		if !supported(b, k) {
			fmt.Println(msg("Skipped", "対象外"), k)
			continue
		}
		if !bytes.Equal(current[k], v) {
			old := string(current[k])
			if old == "" {
				old = msg("(not set)", "(未設定)")
			}
			fmt.Println(k, old, "->", string(v))
			changes[k] = v
		}
	}
	if len(changes) == 0 {
		fmt.Println(msg("No changes.", "変更なし"))
		return nil
	}
	if !*apply {
		fmt.Println(msg("Preview only. Add --apply to save changes.", "プレビューのみ。反映には --apply を追加してください"))
		return nil
	}
	if err = guard(b); err != nil {
		return err
	}
	_, data, err := transform(b, raw, changes)
	if err != nil {
		return err
	}
	if err = save(path, raw, data); err != nil {
		return err
	}
	fmt.Printf(msg("Settings applied: %d\n", "%d 項目を反映\n"), len(changes))
	return nil
}
func main() {
	if len(os.Args) == 2 && (os.Args[1] == "--help" || os.Args[1] == "-h") {
		fmt.Println(usage())
		return
	}
	if err := run(os.Args[1:], checkClosed); err != nil {
		fmt.Fprintln(os.Stderr, msg("Error:", "エラー:"), err)
		os.Exit(1)
	}
}
