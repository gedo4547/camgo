//go:build !linux && !windows

package gpuinfo

// NVML is only loaded on Linux and Windows. Other platforms rely on their
// own collectors (see collectors_*.go).
func newNVMLCollector() Collector { return nil }
