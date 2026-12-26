//go:build !windows

package main

import (
	"os/exec"
	"strings"
)

func processes() ([]string, error) {
	data, err := exec.Command("ps", "-A", "-o", "comm=").Output()
	return strings.Split(string(data), "\n"), err
}
