package pkg

import (
	"fmt"
	"math"
	"sort"
)

func CalcuateCpuWasteByNamespce(nscpuinfo NamespaceCpuInfo) float64 {
	count := float64(0)
	for _, deploymentcpuinfo := range nscpuinfo.DeploymentCpuInfoLists {
		for _, podcpuinfo := range deploymentcpuinfo.podCpuInfoLists {
			for _, containercpuinfo := range podcpuinfo.ContainerCpuInfoLists {
				count += CalcuateCpuWaste(containercpuinfo)
			}
		}
	}
	for _, statefulsetcpuinfo := range nscpuinfo.StateFulSetCpuInfoLists {
		for _, podcpuinfo := range statefulsetcpuinfo.PodCpuInfoLists {
			for _, containercpuinfo := range podcpuinfo.ContainerCpuInfoLists {
				count += CalcuateCpuWaste(containercpuinfo)
			}
		}
	}
	return count
}

func CalcuateMemoryWasteByNamespce(nsmemoryinfo NamespaceMemoryInfo) float64 {
	count := float64(0)
	for _, deploymentmemoryinfo := range nsmemoryinfo.DeploymentMemoryInfoLists {
		for _, podmemoryinfo := range deploymentmemoryinfo.podMemoryInfoLists {
			for _, containermemoryinfo := range podmemoryinfo.ContainerMemoryInfoLists {
				count += CalcuateMemoryWaste(containermemoryinfo)
			}
		}
	}
	for _, statefulsetmemoryinfo := range nsmemoryinfo.StateFulSetMemoryInfoLists {
		for _, podmemoryinfo := range statefulsetmemoryinfo.PodMemoryInfoLists {
			for _, containermemoryinfo := range podmemoryinfo.ContainerMemoryInfoLists {
				count += CalcuateMemoryWaste(containermemoryinfo)
			}
		}
	}
	return count
}





/*
func CalcuateCpuWasteByUnit(cpuinfounit WasteCpuInfoUnit) float64 {
	count := float64(0)
	for _, podcpuinfo := range cpuinfounit.PodCpuInfoLists {
		for _, containercpuinfo := range podcpuinfo.ContainerCpuInfoLists {
			count += CalcuateCpuWaste(containercpuinfo)
		}

	}
	return count
}
*/

func CalcuateCpuWasteByUnit(podcpuinfomap map[string]PodCpuInfo) float64 {
	count := float64(0)
	for _, podcpuinfo := range podcpuinfomap {
		for _, containercpuinfo := range podcpuinfo.ContainerCpuInfoLists {
			count += CalcuateCpuWaste(containercpuinfo)
		}

	}
	return count
}


func CalcuateMemoryWasteByUnit(podmemoryinfomap map[string]PodMemoryInfo) float64 {
	count := float64(0)
	for _, podmemoryinfo := range podmemoryinfomap {
		for _, containermemoryinfo := range podmemoryinfo.ContainerMemoryInfoLists {
			count += CalcuateMemoryWaste(containermemoryinfo)
		}

	}
	return count
}



func CalcuateCpuWaste(containercpuinfo ContainerCpuResourceInfo) float64 {
	var wastecpu float64
	wastecpu = containercpuinfo.RequestCpu.AsFloat64Slow() - float64(containercpuinfo.CpuUsage)
	if wastecpu < 0 {
		wastecpu = 0
	}

	return wastecpu
}

func CalcuateMemoryWaste(containermemoryinfo ContainerMemoryResourceInfo) float64 {
	var wastememory float64
	wastememory = containermemoryinfo.RequestMemory.AsFloat64Slow() - float64(containermemoryinfo.MemoryUsage)
	if wastememory < 0 {
		wastememory = 0
	}

	return wastememory
}



func GetSuggestedCpuRequest(podcpuinfo PodCpuInfo) map[string]float64 {
	suggestedcpurequest := make(map[string]float64)
	for containername, maxcpusage := range podcpuinfo.ContainerMaxCpuUsageMap {
		suggestedcpurequest[containername] = maxcpusage
	}
	for containername, containercpuinfo := range podcpuinfo.ContainerCpuInfoLists {

		if containercpuinfo.RequestCpu.AsFloat64Slow() < suggestedcpurequest[containername] {
			suggestedcpurequest[containername] = containercpuinfo.RequestCpu.AsFloat64Slow()
		}

		//suggestedcpurequest[containername] = GetSuggestedCpuRequestByContainer(containercpuinfo)
	}
	// if the container cpu request is less than the max cpu usage, then return the cpu request
	//if containercpuinfo.RequestCpu.AsFloat64Slow() < float64(containercpuinfo.MaxCpuUsage) {
	//	return containercpuinfo.RequestCpu.String()
	//}
	return suggestedcpurequest
	//return fmt.Sprintf("%dm", int64(math.Ceil(float64(containercpuinfo.MaxCpuUsage*1000))))
}


func GetSuggestedMemoryRequest(podmeminfo PodMemoryInfo) map[string]float64 {
	suggestedmemoryrequest := make(map[string]float64)
	for containername, maxmemoryusage := range podmeminfo.ContainerMaxMemoryUsageMap {
		suggestedmemoryrequest[containername] = maxmemoryusage
	}
	return suggestedmemoryrequest
}

func GetSuggestedMemoryLimit(podmeminfo PodMemoryInfo) map[string]float64 {
	suggestedmemorylimit := make(map[string]float64)
	for containername, maxmemoryusage := range podmeminfo.ContainerMaxMemoryUsageMap {
		suggestedmemorylimit[containername] = maxmemoryusage
	}
	return suggestedmemorylimit
}


func GetHumanReadableMemoryRequest(memrequest map[string]float64) map[string]string {
	humanreadablecpureq := make(map[string]string)
	for containername, suggestedmemreq := range memrequest {
		humanreadablecpureq[containername] = ByteCountSI(int64(suggestedmemreq))
	}
	return humanreadablecpureq
}

// code from https://yourbasic.org/golang/formatting-byte-size-to-human-readable-format/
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



func GetHumanReadableCpuRequest(cpusuggestedcpureq map[string]float64) map[string]string {
	humanreadablecpureq := make(map[string]string)
	for containername, suggestedcpureq := range cpusuggestedcpureq {
		humanreadablecpureq[containername] = fmt.Sprintf("%dm", int64(math.Ceil(suggestedcpureq*1000)))
	}
	return humanreadablecpureq
}

func GetSuggestedCpuLimit(podcpuinfo PodCpuInfo) map[string]float64 {
	//suggestedcpurequest := GetSuggestedCpuRequest(podcpuinfo)
	//suggestedcpulimit := make(map[string]string)
	suggestedcpulimitmap := make(map[string]float64)
	for containername, containercpuinfo := range podcpuinfo.ContainerCpuInfoLists {
		suggestedcpurequestmap := GetSuggestedCpuRequest(podcpuinfo)
		suggestedcpurequest := suggestedcpurequestmap[containername]
		//onehundredtimescpurequest := (float64(suggestedcpurequest) / float64(1000)) * float64(100)
		onehundredtimescpurequest := suggestedcpurequest * 100
		if onehundredtimescpurequest >= 24 {
			onehundredtimescpurequest = 24
		}
		//log.Debug().Msgf("the original suggested cpu request is %f,one hundred times cpu request is %f", suggestedcpurequest, onehundredtimescpurequest)
		if int64(onehundredtimescpurequest) > containercpuinfo.LimitCpu.Value() {
			// convert the onehundredtimescpurequest to string like the limit cpu
			suggestedcpulimitmap[containername] = math.Ceil(onehundredtimescpurequest)
			//return fmt.Sprintf("%d", int(math.Ceil(onehundredtimescpurequest))), nil
		} else {
			//return containercpuinfo.LimitCpu.String(), nil
			suggestedcpulimitmap[containername] = float64(containercpuinfo.LimitCpu.AsFloat64Slow())
		}
	}
	return suggestedcpulimitmap

}

func SortByNamespaceCpuWaste(nscpuinfolist []NamespaceCpuInfo) []NamespaceCpuInfo {
	sort.Slice(nscpuinfolist, func(i, j int) bool {
		return CalcuateCpuWasteByNamespce(nscpuinfolist[i]) > CalcuateCpuWasteByNamespce(nscpuinfolist[j])
	})
	return nscpuinfolist
}

func SortByNamespaceMemoryWaste(nsmemoryinfolist []NamespaceMemoryInfo) []NamespaceMemoryInfo {
	sort.Slice(nsmemoryinfolist, func(i, j int) bool {
		return CalcuateMemoryWasteByNamespce(nsmemoryinfolist[i]) > CalcuateMemoryWasteByNamespce(nsmemoryinfolist[j])
	})
	return nsmemoryinfolist
}