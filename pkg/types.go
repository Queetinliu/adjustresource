package pkg

import (
	"github.com/prometheus/common/model"
	"k8s.io/apimachinery/pkg/api/resource"
)

const concurrentlimit = 50

type ContainerCpuResourceInfo struct {
	RequestCpu *resource.Quantity
	LimitCpu   *resource.Quantity
	CpuUsage   model.SampleValue
}

type ContainerMemoryResourceInfo struct {
	RequestMemory *resource.Quantity
	LimitMemory   *resource.Quantity
	MemoryUsage   model.SampleValue
}

type PodCpuInfo struct {
	ContainerMaxCpuUsageMap map[string]float64                  // container and max cpu usage map
	ContainerCpuInfoLists   map[string]ContainerCpuResourceInfo // container and cpu request and limit map
}

type PodMemoryInfo struct {
	ContainerMaxMemoryUsageMap map[string]float64                     // container and max memory usage map
	ContainerMemoryInfoLists   map[string]ContainerMemoryResourceInfo // container and memory request and limit map
}

type DeploymentCpuInfo struct {
	DeploymentName  string
	podCpuInfoLists map[string]PodCpuInfo // podname and container cpu info map
}

type DeploymentMemoryInfo struct {
	DeploymentName     string
	podMemoryInfoLists map[string]PodMemoryInfo // podname and container memory info map
}

type StateFulSetCpuInfo struct {
	StateFulSetName string
	PodCpuInfoLists map[string]PodCpuInfo
}

type StateFulSetMemoryInfo struct {
	StateFulSetName    string
	PodMemoryInfoLists map[string]PodMemoryInfo
}

type NamespaceCpuInfo struct {
	NamespaceName           string
	DeploymentCpuInfoLists  []DeploymentCpuInfo
	StateFulSetCpuInfoLists []StateFulSetCpuInfo
	WastedCpu               float64
}

type NamespaceMemoryInfo struct {
	NamespaceName              string
	DeploymentMemoryInfoLists  []DeploymentMemoryInfo
	StateFulSetMemoryInfoLists []StateFulSetMemoryInfo
	WastedMemory                float64
}

// depoyment or statefulset as the unit to calculate waste cpu
type WasteCpuInfoUnit struct {
	NamespaceName   string
	SubjectName     string
	PodCpuInfoLists map[string]PodCpuInfo // pod name and container cpu info map
	WastedCpu       float64
}

type WasteMemoryInfoUnit struct {
	NamespaceName      string
	SubjectName        string
	PodMemoryInfoLists map[string]PodMemoryInfo // pod name and container memory
	WastedMemory       float64
}
