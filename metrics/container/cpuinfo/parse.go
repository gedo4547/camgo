package cpuinfo

import (
	"bufio"
	"io"
	"path"
	"strconv"
	"strings"
)

// parseUint 宽松解析十进制无符号整数，失败返回 ok=false。
func parseUint(s string) (uint64, bool) {
	v, err := strconv.ParseUint(strings.TrimSpace(s), 10, 64)
	return v, err == nil
}

// parseStats 解析 "key value" 形式的 cgroup 文件（cpu.stat / memory.stat）。
func parseStats(r io.Reader) map[string]string {
	m := make(map[string]string)
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) >= 2 {
			m[f[0]] = f[1]
		}
	}
	return m
}

// parseMeminfo 解析 /proc/meminfo，返回 kB 单位的 MemTotal / MemAvailable。
// 老内核没有 MemAvailable 时用 MemFree + Buffers + Cached 近似。
func parseMeminfo(r io.Reader) (totalKB, availKB uint64, err error) {
	vals := parseStats(r)
	totalKB, _ = parseUint(vals["MemTotal:"])
	availKB, ok := parseUint(vals["MemAvailable:"])
	if !ok {
		free, _ := parseUint(vals["MemFree:"])
		buffers, _ := parseUint(vals["Buffers:"])
		cached, _ := parseUint(vals["Cached:"])
		availKB = free + buffers + cached
	}
	return totalKB, availKB, nil
}

type mountInfo struct {
	root         string
	mountPoint   string
	fstype       string
	superOptions []string
}

// parseMountInfo 解析 /proc/self/mountinfo。
func parseMountInfo(r io.Reader) ([]mountInfo, error) {
	var out []mountInfo
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		sep := -1
		for i, v := range f {
			if v == "-" {
				sep = i
				break
			}
		}
		if sep < 5 {
			continue
		}
		m := mountInfo{
			root:       unescapeMount(f[3]),
			mountPoint: unescapeMount(f[4]),
			fstype:     "",
		}
		if sep+1 < len(f) {
			m.fstype = f[sep+1]
		}
		if sep+3 < len(f) {
			m.superOptions = strings.Split(f[sep+3], ",")
		}
		out = append(out, m)
	}
	return out, sc.Err()
}

func unescapeMount(s string) string {
	r := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	return r.Replace(s)
}

// parseCgroupLines 解析 /proc/self/cgroup。
// v2Path 形如 "/xxx"；v1Paths 的 key 是 controller 名（memory、cpuacct 等）。
func parseCgroupLines(r io.Reader) (v2Path string, v1Paths map[string]string, err error) {
	v1Paths = make(map[string]string)
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		f := strings.Split(line, ":")
		if len(f) != 3 {
			continue
		}
		if f[0] == "0" && f[1] == "" {
			v2Path = f[2]
			continue
		}
		for _, c := range strings.Split(f[1], ",") {
			if c != "" {
				v1Paths[c] = f[2]
			}
		}
	}
	return v2Path, v1Paths, sc.Err()
}

// joinCgroupDir 把 mountinfo 的挂载点、root 与 /proc/self/cgroup 的路径拼成实际目录。
// 在 cgroup namespace 中 /proc/self/cgroup 常显示为 "/"，此时直接使用挂载点。
func joinCgroupDir(m mountInfo, cgPath string) string {
	if cgPath == "" || cgPath == "/" {
		return m.mountPoint
	}
	rel := cgPath
	if m.root == "/" {
		rel = strings.TrimPrefix(cgPath, "/")
	} else if strings.HasPrefix(cgPath, m.root) {
		rel = strings.TrimPrefix(strings.TrimPrefix(cgPath, m.root), "/")
	}
	return path.Join(m.mountPoint, rel)
}
