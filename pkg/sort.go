package pkg

import (
	"fmt"
	"math"
	"sort"
)

// CalcuateCpuWasteByNamespce calculates the total CPU waste for a namespace.
func CalcuateCpuWasteByNamespce(nscpuinfo NamespaceCpuInfo) float64 {
	count := float64(0)
	for _, deploymentcpuinfo := range nscpuinfo.DeploymentCpuInfoLists {
		for _, podcpuinfo := range deploymentcpuinfo.podCpuInfoLists {
			for _, containercpuinfo := range podcpuinfo.ContainerInfoLists{
				count += CalcuateCpuWaste(*containercpuinfo)
			}
		}
	}
	for _, statefulsetcpuinfo := range nscpuinfo.StateFulSetCpuInfoLists {
		for _, podcpuinfo := range statefulsetcpuinfo.PodCpuInfoLists {
			for _, containercpuinfo := range podcpuinfo.ContainerInfoLists {
				count += CalcuateCpuWaste(*containercpuinfo)
			}
		}
	}
	return count
}

// CalcuateMemoryWasteByNamespce calculates the total memory waste for a namespace.
func CalcuateMemoryWasteByNamespce(nsmemoryinfo NamespaceMemoryInfo) float64 {
	count := float64(0)
	for _, deploymentmemoryinfo := range nsmemoryinfo.DeploymentMemoryInfoLists {
		for _, podmemoryinfo := range deploymentmemoryinfo.podMemoryInfoLists {
			for _, containermemoryinfo := range podmemoryinfo.ContainerInfoLists {
				count += CalcuateMemoryWaste(*containermemoryinfo)
			}
		}
	}
	for _, statefulsetmemoryinfo := range nsmemoryinfo.StateFulSetMemoryInfoLists {
		for _, podmemoryinfo := range statefulsetmemoryinfo.PodMemoryInfoLists {
			for _, containermemoryinfo := range podmemoryinfo.ContainerInfoLists {
				count += CalcuateMemoryWaste(*containermemoryinfo)
			}
		}
	}
	return count
}

// CalcuateCpuWasteByUnit calculates the total CPU waste for a unit (map of PodCpuInfo).
func CalcuateCpuWasteByUnit(podcpuinfomap map[string]PodCpuInfo) float64 {
	count := float64(0)
	for _, podcpuinfo := range podcpuinfomap {
		for _, containercpuinfo := range podcpuinfo.ContainerInfoLists {
			count += CalcuateCpuWaste(*containercpuinfo)
		}
	}
	return count
}

// CalcuateMemoryWasteByUnit calculates the total memory waste for a unit (map of PodMemoryInfo).
func CalcuateMemoryWasteByUnit(podmemoryinfomap map[string]PodMemoryInfo) float64 {
	count := float64(0)
	for _, podmemoryinfo := range podmemoryinfomap {
		for _, containermemoryinfo := range podmemoryinfo.ContainerInfoLists {
			count += CalcuateMemoryWaste(*containermemoryinfo)
		}
	}
	return count
}

// CalcuateCpuWaste calculates the CPU waste for a single container.
func CalcuateCpuWaste(containercpuinfo ContainerCpuResourceInfo) float64 {
	var wastecpu float64
	wastecpu = containercpuinfo.Request.AsApproximateFloat64() - containercpuinfo.GetUsage()
	if wastecpu < 0 {
		wastecpu = 0
	}

	return wastecpu
}

// CalcuateMemoryWaste calculates the memory waste for a single container.
func CalcuateMemoryWaste(containermemoryinfo ContainerMemoryResourceInfo) float64 {
	var wastememory float64
	wastememory = containermemoryinfo.Request.AsApproximateFloat64() - containermemoryinfo.GetUsage()
	if wastememory < 0 {
		wastememory = 0
	}

	return wastememory
}

// GetSuggestedCpuRequest calculates the suggested CPU request for each container in a pod.
func GetSuggestedCpuRequest(podcpuinfo PodCpuInfo) map[string]float64 {
	suggestedcpurequest := make(map[string]float64)
    // the podcpuinfo.ContainerMaxResourceUsage use the container name as key, it can replace ContainerMaxCpuUsageMap
	for containername, maxcpusage := range podcpuinfo.ContainerMaxResourceUsage {
		suggestedcpurequest[containername] = maxcpusage 
	}
	for containername, containercpuinfo := range podcpuinfo.ContainerInfoLists {

		if containercpuinfo.Request.AsApproximateFloat64() < suggestedcpurequest[containername] {
			suggestedcpurequest[containername] = containercpuinfo.Request.AsApproximateFloat64()
		}

	}
	return suggestedcpurequest
}

// GetSuggestedMemoryRequest calculates the suggested memory request for each container in a pod.
func GetSuggestedMemoryRequest(podmeminfo PodMemoryInfo) map[string]float64 {
	suggestedmemoryrequest := make(map[string]float64)
    // the podmeminfo.ContainerMaxResourceUsage use the container name as key, it can replace ContainerMaxMemoryUsageMap
	for containername, maxmemoryusage := range podmeminfo.ContainerMaxResourceUsage {
		suggestedmemoryrequest[containername] = maxmemoryusage
	}
	return suggestedmemoryrequest
}

// GetSuggestedMemoryLimit calculates the suggested memory limit for each container in a pod.
func GetSuggestedMemoryLimit(podmeminfo PodMemoryInfo) map[string]float64 {
	suggestedmemorylimit := make(map[string]float64)
    // the podmeminfo.ContainerMaxResourceUsage use the container name as key, it can replace ContainerMaxMemoryUsageMap
	for containername, maxmemoryusage := range podmeminfo.ContainerMaxResourceUsage {
		suggestedmemorylimit[containername] = maxmemoryusage
	}
	return suggestedmemorylimit
}

// GetHumanReadableMemoryRequest converts memory request values to human-readable strings.
func GetHumanReadableMemoryRequest(memrequest map[string]float64) map[string]string {
	humanreadablecpureq := make(map[string]string)
	for containername, suggestedmemreq := range memrequest {
		humanreadablecpureq[containername] = ByteCountSI(int64(suggestedmemreq))
	}
	return humanreadablecpureq
}

// ByteCountSI converts bytes to a human-readable format (SI units).
func ByteCountSI(b int64) string {
	const unit = 1000
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB",
		float64(b)/float64(div), "kMGTPE"[exp])
}

// GetHumanReadableCpuRequest converts CPU request values to human-readable strings (millicores).
func GetHumanReadableCpuRequest(cpusuggestedcpureq map[string]float64) map[string]string {
	humanreadablecpureq := make(map[string]string)
	for containername, suggestedcpureq := range cpusuggestedcpureq {
		humanreadablecpureq[containername] = fmt.Sprintf("%dm", int64(math.Ceil(suggestedcpureq*1000)))
	}
	return humanreadablecpureq
}

// GetSuggestedCpuLimit calculates the suggested CPU limit for each container in a pod.
func GetSuggestedCpuLimit(podcpuinfo PodCpuInfo) map[string]float64 {
	suggestedcpulimitmap := make(map[string]float64)
	for containername, containercpuinfo := range podcpuinfo.ContainerInfoLists {
		suggestedcpurequestmap := GetSuggestedCpuRequest(podcpuinfo)
		suggestedcpurequest := suggestedcpurequestmap[containername]
		onehundredtimescpurequest := suggestedcpurequest * 100
		if onehundredtimescpurequest >= 24 {
			onehundredtimescpurequest = 24
		}
		if int64(onehundredtimescpurequest) > containercpuinfo.Limit.Value() {
			suggestedcpulimitmap[containername] = math.Ceil(onehundredtimescpurequest)
		} else {
			suggestedcpulimitmap[containername] = float64(containercpuinfo.Limit.AsApproximateFloat64())
		}
	}
	return suggestedcpulimitmap
}

// SortByNamespaceCpuWaste sorts a list of NamespaceCpuInfo by CPU waste in descending order.
func SortByNamespaceCpuWaste(nscpuinfolist []NamespaceCpuInfo) []NamespaceCpuInfo {
	sort.Slice(nscpuinfolist, func(i, j int) bool {
		return CalcuateCpuWasteByNamespce(nscpuinfolist[i]) > CalcuateCpuWasteByNamespce(nscpuinfolist[j])
	})
	return nscpuinfolist
}

// SortByNamespaceMemoryWaste sorts a list of NamespaceMemoryInfo by memory waste in descending order.
func SortByNamespaceMemoryWaste(nsmemoryinfolist []NamespaceMemoryInfo) []NamespaceMemoryInfo {
	sort.Slice(nsmemoryinfolist, func(i, j int) bool {
		return CalcuateMemoryWasteByNamespce(nsmemoryinfolist[i]) > CalcuateMemoryWasteByNamespce(nsmemoryinfolist[j])
	})
	return nsmemoryinfolist
}
