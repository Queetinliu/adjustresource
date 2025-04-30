package pkg

import (
)

type CpuInfo struct {
	WorkLoadType string 
    PodCpuInfoLists map[string]PodCpuInfo // podname and container cpu info map
	WorkLoadName string
}


/*
type DeploymentCpuInfo struct {
	DeploymentName  string
	podCpuInfoLists map[string]PodCpuInfo // podname and container cpu info map
}
*/

type DeploymentMemoryInfo struct {
	DeploymentName     string
	podMemoryInfoLists map[string]PodMemoryInfo // podname and container memory info map
}
/*
type StateFulSetCpuInfo struct {
	StateFulSetName string
	PodCpuInfoLists map[string]PodCpuInfo
}
*/
type StateFulSetMemoryInfo struct {
	StateFulSetName    string
	PodMemoryInfoLists map[string]PodMemoryInfo
}

type NamespaceCpuInfo struct {
	NamespaceName           string
	CpuInfoLists  []CpuInfo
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
