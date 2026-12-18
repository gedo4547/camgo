//go:build windows

package gpuinfo

import (
	"errors"
	"fmt"
	"syscall"
)

func nvmlOpenLibrary() (uintptr, error) {
	candidates := []string{
		"nvml.dll",
		"C:\\Windows\\System32\\nvml.dll",
		"C:\\Program Files\\NVIDIA Corporation\\NVSMI\\nvml.dll",
	}
	var errs []error
	for _, name := range candidates {
		h, err := syscall.LoadLibrary(name)
		if err == nil {
			return uintptr(h), nil
		}
		errs = append(errs, fmt.Errorf("%s: %w", name, err))
	}
	return 0, errors.Join(errs...)
}

func nvmlLoadSymbol(handle uintptr, name string) (uintptr, error) {
	p, err := syscall.GetProcAddress(syscall.Handle(handle), name)
	if err != nil {
		return 0, err
	}
	return uintptr(p), nil
}
