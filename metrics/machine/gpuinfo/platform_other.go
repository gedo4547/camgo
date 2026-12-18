//go:build !linux && !windows && !darwin

package gpuinfo

import "fmt"

func collectPlatform(skipNVIDIA bool) ([]GPU, error) {
	return nil, fmt.Errorf("该操作系统没有内置采集后端，请通过 nvidia-smi 或自行扩展 platform_<os>.go")
}
