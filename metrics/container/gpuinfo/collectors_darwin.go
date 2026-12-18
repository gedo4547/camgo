//go:build darwin

package gpuinfo

func DefaultCollectors() []Collector {
	return []Collector{&macOSCollector{}}
}
