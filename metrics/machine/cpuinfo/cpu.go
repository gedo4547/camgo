package cpuinfo

import (
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
)

// CPUPercent 返回物理机的 CPU 使用百分比。
// interval 是采样间隔，建议 >= 200ms（通常用 1s），太短会得到无意义的瞬时值。
// perCPU=true 时返回每个逻辑 CPU 的使用率，false 时只有一个元素：整机使用率。
func CpuPercent(interval time.Duration, perCPU bool) ([]float64, error) {
	return cpu.Percent(interval, perCPU)
}

// MemoryUsage 返回物理机的总内存、已使用内存（字节）和使用百分比。
// Total 为物理内存总量，不含 swap；Used 为各平台统一口径的已用内存。
func MemoryUsage() (total, used uint64, usedPercent float64, err error) {
	v, err := mem.VirtualMemory()
	if err != nil {
		return 0, 0, 0, err
	}
	return v.Total, v.Used, v.UsedPercent, nil
}
