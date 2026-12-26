package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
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
	switch runtime.GOOS {
	case "windows":
		dir = filepath.Join(os.Getenv("LOCALAPPDATA"), info.desktop, "User Data")
	case "darwin":
		dir = filepath.Join(home, "Library/Application Support", info.desktop)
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
	return "Preferences"
}

func write(f *os.File, raw []byte) error {
	_, err := f.Write(raw)
	if err == nil {
		err = f.Sync()
	}
	return errors.Join(err, f.Close())
}

const usage = "browser-settings list BROWSER\nbrowser-settings export BROWSER FILE [--profile DIR]\nBROWSER = brave"

func run(args []string) error {
	if len(args) < 2 {
		return errors.New(usage)
	}
	op, b := args[0], args[1]
	if _, ok := browsers[b]; !ok {
		return errors.New(usage)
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
	if len(args) < 3 || op != "export" {
		return errors.New(usage)
	}
	flags := flag.NewFlagSet(op, flag.ContinueOnError)
	dir := flags.String("profile", "", "プロファイルのディレクトリ")
	if err := flags.Parse(args[3:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New(usage)
	}
	if *dir == "" {
		paths, err := profiles(b)
		if err != nil {
			return err
		}
		if len(paths) != 1 {
			return errors.New("listで確認して --profile を指定してください")
		}
		*dir = paths[0]
	}
	path := filepath.Join(*dir, filename(b))
	fmt.Println("対象", path)
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	current, _, err := transform(b, raw)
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
		fmt.Println(len(current), "項目を保存", args[2])
		return nil
	}
	return errors.New(usage)
}
func main() {
	if len(os.Args) == 2 && os.Args[1] == "--help" {
		fmt.Println(usage)
		return
	}
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
