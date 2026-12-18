package metrics

type EnvironmentCollector interface {
	GetCpuCorrelativeInfo() CpuCorrelativeInfo
	GetGpuCorrelativeInfo() []GpuCorrelativeInfo
}

type CpuCorrelativeInfo struct {
	Percentage       float64 `json:"Percentage"`
	UsedMemoryBytes  uint64  `json:"UsedBytes"`
	TotalMemoryBytes uint64  `json:"TotalBytes"`
}

type GpuCorrelativeInfo struct {
	Index                 int32   `json:"Index"`
	Name                  string  `json:"Name"`
	Percentage            float64 `json:"Percentage"`
	UsedVideoMemoryBytes  uint64  `json:"UsedVideoMemoryBytes"`
	TotalVideoMemoryBytes uint64  `json:"TotalVideoMemoryBytes"`
}
