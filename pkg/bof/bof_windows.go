//go:build windows

package bof

import (
	"syscall"
)

func loadDLLWindows(name string) (uintptr, error) {
	mod, err := syscall.LoadDLL(name)
	if err != nil {
		return 0, err
	}
	return uintptr(mod.Handle), nil
}

func getProcAddressWindows(module uintptr, name string) (uintptr, error) {
	proc, err := syscall.GetProcAddress(syscall.Handle(module), name)
	if err != nil {
		return 0, err
	}
	return uintptr(proc), nil
}
