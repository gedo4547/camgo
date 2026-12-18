//go:build linux

package gpuinfo

// DefaultCollectors orders backends by fidelity: NVML is the most precise for
// NVIDIA, then vendor CLIs, then kernel sysfs as a last resort.
func DefaultCollectors() []Collector {
	return []Collector{
		newNVMLCollector(),
		&nvidiaSMICollector{},
		&rocmSMICollector{},
		&drmSysFSCollector{},
	}
}
