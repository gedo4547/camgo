//go:build !linux && !windows

package cpuinfo

import "fmt"

// Take 在缺乏原生实现的平台上返回明确错误，而不是给出误导性的数字。
func Take() (Snapshot, error) {
	return Snapshot{}, fmt.Errorf("containerstats: 当前平台不支持容器指标采集；cgroup 为 Linux 特性，请用 GOOS=linux 编译后运行")
}
