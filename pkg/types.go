package pkg

import ()

type WorkLoad struct {
	Type      string
	Name      string
	Namespace string
}

type CpuInfo struct {
	WorkLoad
	PodCpuInfoLists map[string]PodCpuInfo // podname and container cpu info map
}

type MemoryInfo struct {
	WorkLoad
	PodMemoryInfoLists map[string]PodMemoryInfo // podname and container memory info map
}

type NameSpaceWasted struct {
	Name   string
	Wasted float64
}

type NameSpaceWastedWithSubjectName struct {
	NameSpaceWasted
	SubjectName string
}

type NamespaceCpuInfo struct {
	NameSpaceWasted
	CpuInfoLists []CpuInfo
}

type NamespaceMemoryInfo struct {
	NameSpaceWasted
	MemoryInfoLists []MemoryInfo
}

// depoyment or statefulset as the unit to calculate waste cpu
type WasteCpuInfoUnit struct {
	PodCpuInfoLists map[string]PodCpuInfo // pod name and container cpu info map
	NameSpaceWastedWithSubjectName
}

type WasteMemoryInfoUnit struct {
	PodMemoryInfoLists map[string]PodMemoryInfo // pod name and container memory
	NameSpaceWastedWithSubjectName
}
