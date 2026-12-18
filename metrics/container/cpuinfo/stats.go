// Package containerstats 采集当前进程所在容器的 CPU 使用率和内存指标。
//
// 特点：
//   - 纯 Go 实现，不依赖 cgo，可以交叉编译。
//   - Linux 下直接读取 cgroup v1 / v2，因此能感知容器自身的 cpu/memory 配额。
//   - Windows 下退化为“进程 + 主机”指标（同样纯 Go syscall）。
//   - 其它平台返回明确错误。
//
// CPU 百分比定义为“单核百分比”：100% 表示占满一个逻辑核，200% 表示占满两个核，
// 与 docker stats 的语义一致。计算方式为
//
//	CPU% = (本次累计 CPU 时间 - 上次累计 CPU 时间) / 两次采样间隔 * 100
//
// 因此需要两次采样；Read() 已经帮你完成采样等待，Snapshot()/CPUPercent() 可供
// 自己控制采样节奏的场景使用。
package cpuinfo

import (
	"fmt"
	"time"
)

// Memory 是内存指标，单位均为字节。
type Memory struct {
	// Total 是容器可用内存总量。有 cgroup 限额时为 limit；无限额时为主机物理内存总量。
	Total uint64
	// Used 是已使用内存，恒等于 Total - Available。
	Used uint64
	// Available 是还可使用的内存。有 cgroup 限额时为 limit - 工作集；无限额时取自
	// 主机的 MemAvailable / AvailablePhys。
	Available uint64
	// WorkingSet 是 cgroup 统计的容器真实工作集（已扣掉可回收的 page cache）。
	// 无 cgroup 时等于进程工作集。
	WorkingSet uint64
	// Limited 表示内存是否受到 cgroup 限额约束。
	Limited bool
	// Source 标明数据来源，例如 "cgroup v2"、"cgroup v1"、"windows host/process"。
	Source string
}

// Snapshot 是一次瞬时采样。CPUUsageNS 是累计值，需要两次采样才能算出百分比。
type Snapshot struct {
	Time       time.Time
	CPUUsageNS uint64
	Memory     Memory
	Source     string
}

// Result 是 Read 的返回值。
type Result struct {
	CPUPercent float64
	Memory     Memory
	Time       time.Time
	Source     string
}

// CPUPercent 计算两次采样之间的 CPU 使用率（单核百分比）。
func CPUPercent(prev, cur Snapshot) float64 {
	dt := cur.Time.Sub(prev.Time)
	if dt <= 0 || cur.CPUUsageNS < prev.CPUUsageNS {
		return 0
	}
	return float64(cur.CPUUsageNS-prev.CPUUsageNS) / float64(dt.Nanoseconds()) * 100
}

// Read 在 interval 内做两次采样并返回 CPU 百分比与最新内存指标。
// interval <= 0 时使用 500ms。
func Read(interval time.Duration) (Result, error) {
	if interval <= 0 {
		interval = 500 * time.Millisecond
	}
	prev, err := Take()
	if err != nil {
		return Result{}, err
	}
	time.Sleep(interval)
	cur, err := Take()
	if err != nil {
		return Result{}, err
	}
	return Result{
		CPUPercent: CPUPercent(prev, cur),
		Memory:     cur.Memory,
		Time:       cur.Time,
		Source:     cur.Source,
	}, nil
}

func (r Result) String() string {
	return fmt.Sprintf("CPU: %.2f%%  Total: %d B  Used: %d B  Available: %d B  WorkingSet: %d B  Source: %s",
		r.CPUPercent, r.Memory.Total, r.Memory.Used, r.Memory.Available, r.Memory.WorkingSet, r.Source)
}
