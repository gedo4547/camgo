//go:build !linux && !windows && !darwin

package gpuinfo

func DefaultCollectors() []Collector { return nil }
