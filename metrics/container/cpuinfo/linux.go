//go:build linux

package cpuinfo

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const clockTickNS = 10_000_000 // Linux USER_HZ 固定为 100

// Take 采集一次瞬时快照。
func Take() (Snapshot, error) {
	s := Snapshot{Time: time.Now()}

	v2Dir, cpuV1Dir, memV1Dir, _ := resolveCgroups()

	var cpuOK, memOK bool
	if v2Dir != "" {
		if u, err := readCPUv2(v2Dir); err == nil {
			s.CPUUsageNS, cpuOK = u, true
		}
		if m, err := readMemV2(v2Dir); err == nil {
			s.Memory, memOK = m, true
		}
		if cpuOK || memOK {
			s.Source = "cgroup v2"
		}
	}
	if !cpuOK || !memOK {
		if u, err := readCPUv1(cpuV1Dir); err == nil {
			s.CPUUsageNS, cpuOK = u, true
		}
		if m, err := readMemV1(memV1Dir); err == nil {
			s.Memory, memOK = m, true
		}
		if cpuOK || memOK {
			s.Source = "cgroup v1"
		}
	}
	// cgroup 不可用时退化为进程/主机视角，仍能给出可用数据。
	if !cpuOK {
		u, err := readProcSelfCPU()
		if err != nil {
			return Snapshot{}, fmt.Errorf("containerstats: 读取 CPU 失败: %w", err)
		}
		s.CPUUsageNS = u
	}
	if !memOK {
		m, err := hostMemory()
		if err != nil {
			return Snapshot{}, fmt.Errorf("containerstats: 读取内存失败: %w", err)
		}
		s.Memory = m
	}
	if s.Source == "" {
		s.Source = "host fallback (/proc)"
	}
	return s, nil
}

// resolveCgroups 解析 cgroup 版本以及 cpu / memory 控制器对应的实际目录。
func resolveCgroups() (v2Dir, cpuV1Dir, memV1Dir string, err error) {
	mf, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return "", "", "", err
	}
	mounts, err := parseMountInfo(mf)
	mf.Close()
	if err != nil {
		return "", "", "", err
	}

	cf, err := os.Open("/proc/self/cgroup")
	if err != nil {
		return "", "", "", err
	}
	v2Path, v1Paths, err := parseCgroupLines(cf)
	cf.Close()
	if err != nil {
		return "", "", "", err
	}

	for _, m := range mounts {
		if m.fstype == "cgroup2" && v2Dir == "" {
			v2Dir = joinCgroupDir(m, v2Path)
		}
		if m.fstype != "cgroup" {
			continue
		}
		for _, c := range m.superOptions {
			switch c {
			case "memory":
				if memV1Dir == "" {
					memV1Dir = joinCgroupDir(m, v1Paths["memory"])
				}
			case "cpuacct", "cpu":
				if cpuV1Dir == "" && (v1Paths["cpuacct"] != "" || v1Paths["cpu"] != "") {
					p := v1Paths["cpuacct"]
					if p == "" {
						p = v1Paths["cpu"]
					}
					cpuV1Dir = joinCgroupDir(m, p)
				}
			}
		}
	}
	return v2Dir, cpuV1Dir, memV1Dir, nil
}

func readUintFile(path string) (uint64, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	v, ok := parseUint(string(b))
	if !ok {
		return 0, fmt.Errorf("无法解析 %s 的内容 %q", path, strings.TrimSpace(string(b)))
	}
	return v, nil
}

func readCPUv2(dir string) (uint64, error) {
	if dir == "" {
		return 0, fmt.Errorf("cgroup v2 目录未知")
	}
	b, err := os.ReadFile(filepath.Join(dir, "cpu.stat"))
	if err != nil {
		return 0, err
	}
	stats := parseStats(bytes.NewReader(b))
	usec, ok := parseUint(stats["usage_usec"])
	if !ok {
		return 0, fmt.Errorf("cpu.stat 缺少 usage_usec")
	}
	return usec * 1000, nil
}

func readCPUv1(dir string) (uint64, error) {
	if dir == "" {
		return 0, fmt.Errorf("cgroup v1 cpuacct 目录未知")
	}
	ns, err := readUintFile(filepath.Join(dir, "cpuacct.usage"))
	if err != nil {
		return 0, err
	}
	return ns, nil
}

func readMemV2(dir string) (Memory, error) {
	if dir == "" {
		return Memory{}, fmt.Errorf("cgroup v2 目录未知")
	}
	limit := uint64(0)
	unlimited := true
	if b, err := os.ReadFile(filepath.Join(dir, "memory.max")); err == nil {
		s := strings.TrimSpace(string(b))
		if s != "max" {
			if v, ok := parseUint(s); ok {
				limit, unlimited = v, false
			}
		}
	}
	current, err := readUintFile(filepath.Join(dir, "memory.current"))
	if err != nil {
		return Memory{}, err
	}
	inactive := uint64(0)
	if f, err := os.Open(filepath.Join(dir, "memory.stat")); err == nil {
		inactive, _ = parseUint(parseStats(f)["inactive_file"])
		f.Close()
	}
	return buildMemory(current, inactive, limit, unlimited, "cgroup v2"), nil
}

func readMemV1(dir string) (Memory, error) {
	if dir == "" {
		return Memory{}, fmt.Errorf("cgroup v1 memory 目录未知")
	}
	limit, err := readUintFile(filepath.Join(dir, "memory.limit_in_bytes"))
	unlimited := err != nil || limit >= uint64(1)<<62
	if unlimited {
		limit = 0
	}
	current, err := readUintFile(filepath.Join(dir, "memory.usage_in_bytes"))
	if err != nil {
		return Memory{}, err
	}
	inactive := uint64(0)
	if f, err := os.Open(filepath.Join(dir, "memory.stat")); err == nil {
		inactive, _ = parseUint(parseStats(f)["inactive_file"])
		f.Close()
	}
	return buildMemory(current, inactive, limit, unlimited, "cgroup v1"), nil
}

// buildMemory 统一计算 cgroup 内存。工作集 = 当前用量 - 可回收 page cache。
// 有配额时 Total 为配额；无配额时使用主机内存，但 WorkingSet 仍然反映容器真实占用。
func buildMemory(current, inactive, limit uint64, unlimited bool, source string) Memory {
	workingSet := current
	if inactive < workingSet {
		workingSet -= inactive
	}
	if unlimited {
		host, err := hostMemory()
		if err == nil {
			return Memory{
				Total:      host.Total,
				Used:       host.Used,
				Available:  host.Available,
				WorkingSet: workingSet,
				Limited:    false,
				Source:     source + " (no limit)",
			}
		}
		return Memory{
			Total:      workingSet,
			Used:       workingSet,
			Available:  0,
			WorkingSet: workingSet,
			Limited:    false,
			Source:     source + " (no limit, host meminfo unavailable)",
		}
	}
	available := uint64(0)
	if workingSet < limit {
		available = limit - workingSet
	}
	return Memory{
		Total:      limit,
		Used:       workingSet,
		Available:  available,
		WorkingSet: workingSet,
		Limited:    true,
		Source:     source,
	}
}

func hostMemory() (Memory, error) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return Memory{}, err
	}
	totalKB, availKB, err := parseMeminfo(f)
	f.Close()
	if err != nil {
		return Memory{}, err
	}
	total, avail := totalKB*1024, availKB*1024
	used := uint64(0)
	if avail <= total {
		used = total - avail
	}
	return Memory{
		Total:      total,
		Used:       used,
		Available:  avail,
		WorkingSet: used,
		Limited:    false,
		Source:     "host /proc/meminfo",
	}, nil
}

// readProcSelfCPU 从 /proc/self/stat 读取进程累计 CPU 时间（utime+stime，单位 ns）。
func readProcSelfCPU() (uint64, error) {
	b, err := os.ReadFile("/proc/self/stat")
	if err != nil {
		return 0, err
	}
	s := string(b)
	i := strings.LastIndex(s, ")")
	if i < 0 {
		return 0, fmt.Errorf("/proc/self/stat 格式异常")
	}
	f := strings.Fields(s[i+1:])
	// f[0]=state(字段3)，因此 utime(字段14)=f[11]，stime(字段15)=f[12]。
	if len(f) < 13 {
		return 0, fmt.Errorf("/proc/self/stat 字段不足")
	}
	u, ok1 := parseUint(f[11])
	st, ok2 := parseUint(f[12])
	if !ok1 || !ok2 {
		return 0, fmt.Errorf("/proc/self/stat CPU 字段无法解析")
	}
	return (u + st) * clockTickNS, nil
}
