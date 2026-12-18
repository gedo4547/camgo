//go:build windows

package cpuinfo

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

var (
	modKernel32              = syscall.NewLazyDLL("kernel32.dll")
	modPsapi                 = syscall.NewLazyDLL("psapi.dll")
	procGetProcessMemoryInfo = modPsapi.NewProc("GetProcessMemoryInfo")
	procGlobalMemoryStatusEx = modKernel32.NewProc("GlobalMemoryStatusEx")
)

// 与 Windows PROCESS_MEMORY_COUNTERS 保持布局一致。
type processMemoryCounters struct {
	CB                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
}

// 与 Windows MEMORYSTATUSEX 保持布局一致。
type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

// Take 在 Windows 上返回“当前进程 CPU 时间 + 主机物理内存”的快照。
// Windows 容器没有 cgroup，这里用纯 syscall 做等价的进程级采集，无任何外部依赖。
func Take() (Snapshot, error) {
	s := Snapshot{Time: time.Now(), Source: "windows host/process"}
	h := syscall.Handle(^uintptr(0)) // GetCurrentProcess() 的伪句柄

	var creation, exit, kernel, user syscall.Filetime
	if err := syscall.GetProcessTimes(h, &creation, &exit, &kernel, &user); err != nil {
		return Snapshot{}, fmt.Errorf("containerstats: GetProcessTimes: %w", err)
	}
	s.CPUUsageNS = filetimeNS(kernel) + filetimeNS(user)

	var pmc processMemoryCounters
	pmc.CB = uint32(unsafe.Sizeof(pmc))
	r, _, e := procGetProcessMemoryInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&pmc)), uintptr(pmc.CB))
	if r == 0 {
		return Snapshot{}, fmt.Errorf("containerstats: GetProcessMemoryInfo: %w", e)
	}

	var ms memoryStatusEx
	ms.Length = uint32(unsafe.Sizeof(ms))
	r, _, e = procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&ms)))
	if r == 0 {
		return Snapshot{}, fmt.Errorf("containerstats: GlobalMemoryStatusEx: %w", e)
	}

	available := ms.AvailPhys
	if available > ms.TotalPhys {
		available = ms.TotalPhys
	}
	s.Memory = Memory{
		Total:      ms.TotalPhys,
		Used:       ms.TotalPhys - available,
		Available:  available,
		WorkingSet: uint64(pmc.WorkingSetSize),
		Limited:    false,
		Source:     s.Source,
	}
	return s, nil
}

// FILETIME 的单位是 100ns。
func filetimeNS(ft syscall.Filetime) uint64 {
	return (uint64(ft.HighDateTime)<<32 | uint64(ft.LowDateTime)) * 100
}
