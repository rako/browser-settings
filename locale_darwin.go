package main

import (
	"os/exec"
	"strings"
)

func systemJapanese() bool {
	data, err := exec.Command("/usr/bin/defaults", "read", "-g", "AppleLanguages").Output()
	if err != nil {
		return false
	}
	first, _, _ := strings.Cut(strings.TrimLeft(string(data), " (\t\r\n"), ",")
	return isJapanese(strings.Trim(first, " \"\t\r\n)"))
}
