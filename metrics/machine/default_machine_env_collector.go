package machine

import (
	"camgo/collections"
	"camgo/metrics"
	"camgo/metrics/machine/cpuinfo"
	"camgo/metrics/machine/gpuinfo"
	"time"
)

type DefaultMachineEnvCollector struct {
}

// GetCpuCorrelativeInfo implements [EnvironmentCollector].
func (d *DefaultMachineEnvCollector) GetCpuCorrelativeInfo() metrics.CpuCorrelativeInfo {
	var cpuPercentage float64 = 0
	ps, err := cpuinfo.CpuPercent(time.Second, false)
	if err == nil {
		cpuPercentage = ps[0]
	}

	var usedBytes uint64 = 0
	var totalBytes uint64 = 0
	t, u, _, err := cpuinfo.MemoryUsage()
	if err == nil {
		usedBytes = u
		totalBytes = t
	}
	return metrics.CpuCorrelativeInfo{
		Percentage:       cpuPercentage,
		UsedMemoryBytes:  usedBytes,
		TotalMemoryBytes: totalBytes,
	}
}

// GetGpuCorrelativeInfo implements [EnvironmentCollector].
func (d *DefaultMachineEnvCollector) GetGpuCorrelativeInfo() []metrics.GpuCorrelativeInfo {
	gpus, _ := gpuinfo.GetGPUsWithErrors()
	if len(gpus) == 0 {
		return []metrics.GpuCorrelativeInfo{}
	}

	infos := collections.NewList[metrics.GpuCorrelativeInfo]()
	for i := 0; i < len(gpus); i++ {
		// err := errs[i]
		// if err != nil {
		// 	continue
		// }
		gpu := gpus[i]
		info := metrics.GpuCorrelativeInfo{
			Index:                 int32(gpu.Index),
			Name:                  gpu.Name,
			Percentage:            gpu.Utilization,
			UsedVideoMemoryBytes:  gpu.VRAMUsed,
			TotalVideoMemoryBytes: gpu.VRAMTotal,
		}
		infos.Add(info)
	}
	arr := infos.ToArray()
	return arr
}
