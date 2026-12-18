package container

import (
	"context"
	"time"

	"github.com/gedo4547/camgo/collections"
	"github.com/gedo4547/camgo/metrics"
	"github.com/gedo4547/camgo/metrics/container/cpuinfo"
	"github.com/gedo4547/camgo/metrics/container/gpuinfo"
)

/*
CPU% 是“单核百分比”：100% = 占满一个逻辑核，200% = 占满两个核，和 docker stats 一致。计算式为 CPU 时间增量 / 真实时间 × 100，不受宿主机 CPU 核数影响。
已使用内存 = memory.current - inactive_file（v2）或 memory.usage_in_bytes - inactive_file（v1），即 Kubernetes 的 working set 口径，扣掉了可回收的 page cache，不会因为文件缓存误报 OOM 风险。
总内存：有限额时是 cgroup limit；无限额时回落为主机物理内存。无限额时 Used/Available 取自主机，但 WorkingSet 仍反映容器真实占用。
跨平台：Linux 支持完整容器指标；Windows 退化为当前进程 CPU 时间 + 主机物理内存；macOS 等平台返回错误（cgroup 本身是 Linux 特性，macOS 上跑 Docker 时程序实际也在 Linux 容器里，用 Linux 构建即可）。
容器内需要挂载 /proc 和 /sys/fs/cgroup，否则会降级到 /proc 兜底。
*/
type DefaultContainerEnvCollector struct {
}

func (d *DefaultContainerEnvCollector) GetCpuCorrelativeInfo() metrics.CpuCorrelativeInfo {
	r, err := cpuinfo.Read(time.Second)
	if err != nil {
		return metrics.CpuCorrelativeInfo{}
	}
	return metrics.CpuCorrelativeInfo{
		Percentage:       r.CPUPercent,
		UsedMemoryBytes:  r.Memory.Used,
		TotalMemoryBytes: r.Memory.Total,
	}
}

func (d *DefaultContainerEnvCollector) GetGpuCorrelativeInfo() []metrics.GpuCorrelativeInfo {
	ctx, cancel := context.WithTimeout(context.Background(), gpuinfo.DefaultTimeout)
	report := gpuinfo.CollectDetailedWith(ctx, gpuinfo.DefaultCollectors(), gpuinfo.DefaultTimeout)
	cancel()
	gpus := collections.NewList[metrics.GpuCorrelativeInfo]()
	for i := 0; i < len(report.GPUs); i++ {
		gpu := report.GPUs[i]
		gpuInfo := metrics.GpuCorrelativeInfo{
			Index:                 int32(gpu.Index),
			Name:                  gpu.Name,
			Percentage:            float64(gpu.UtilGPU),
			UsedVideoMemoryBytes:  gpu.MemoryUsed,
			TotalVideoMemoryBytes: gpu.MemoryTotal,
		}
		gpus.Add(gpuInfo)
	}
	return gpus.ToArray()
}
