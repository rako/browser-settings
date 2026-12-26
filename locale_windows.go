package main

import "syscall"

func systemJapanese() bool {
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage")
	if proc.Find() != nil {
		return false
	}
	lang, _, _ := proc.Call()
	// The low ten bits of a LANGID identify the primary language.
	return lang&0x3ff == 0x11
}
