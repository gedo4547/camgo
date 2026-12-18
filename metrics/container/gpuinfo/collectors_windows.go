//go:build windows

package gpuinfo

func DefaultCollectors() []Collector {
	return []Collector{
		newNVMLCollector(),
		&nvidiaSMICollector{},
	}
}
