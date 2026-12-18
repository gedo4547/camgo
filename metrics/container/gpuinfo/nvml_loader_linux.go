//go:build linux

package gpuinfo

import (
	"errors"
	"fmt"

	"github.com/ebitengine/purego"
)

func nvmlOpenLibrary() (uintptr, error) {
	// The NVIDIA container toolkit normally mounts libnvidia-ml.so.1 into the
	// container. Try the soname first (uses the dynamic loader cache), then
	// the common distro and NGC image locations.
	candidates := []string{
		"libnvidia-ml.so.1",
		"/usr/lib/x86_64-linux-gnu/libnvidia-ml.so.1",
		"/usr/lib/aarch64-linux-gnu/libnvidia-ml.so.1",
		"/usr/lib64/libnvidia-ml.so.1",
		"/usr/local/nvidia/lib64/libnvidia-ml.so.1",
	}
	var errs []error
	for _, name := range candidates {
		h, err := purego.Dlopen(name, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err == nil {
			return h, nil
		}
		errs = append(errs, fmt.Errorf("%s: %w", name, err))
	}
	return 0, errors.Join(errs...)
}

func nvmlLoadSymbol(handle uintptr, name string) (uintptr, error) {
	return purego.Dlsym(handle, name)
}
