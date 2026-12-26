package main

import (
	"syscall"
	"unsafe"
)

func processes() ([]string, error) {
	h, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer syscall.CloseHandle(h)
	var p syscall.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	var result []string
	for err = syscall.Process32First(h, &p); err == nil; err = syscall.Process32Next(h, &p) {
		result = append(result, syscall.UTF16ToString(p.ExeFile[:]))
	}
	if err != syscall.ERROR_NO_MORE_FILES {
		return nil, err
	}
	return result, nil
}
