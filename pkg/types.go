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

type DeploymentCpuInfo struct {
	DeploymentName  string
	podCpuInfoLists map[string]PodCpuInfo // podname and container cpu info map
}
type PodCpuInfo struct {
	ContainerMaxCpuUsageMap map[string]float64                  // container and max cpu usage map
	ContainerCpuInfoLists   map[string]ContainerCpuResourceInfo // container and cpu request and limit map
}

type StateFulSetCpuInfo struct {
	StateFulSetName string
	PodCpuInfoLists map[string]PodCpuInfo
}
type NamespaceCpuInfo struct {
	NamespaceName           string
	DeploymentCpuInfoLists  []DeploymentCpuInfo
	StateFulSetCpuInfoLists []StateFulSetCpuInfo
	WastedCpu               float64
}

type ContainerCpuReqLimit struct {
	RequestCpu *resource.Quantity
	LimitCpu   *resource.Quantity
}

// depoyment or statefulset as the unit to calculate waste cpu
type WasteCpuInfoUnit struct {
	NamespaceName   string
	SubjectName     string
	PodCpuInfoLists map[string]PodCpuInfo // pod name and container cpu info map
	WastedCpu       float64
}
