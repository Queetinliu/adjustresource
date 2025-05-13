package pkg

import (
	"fmt"
	"math"
	"sort"
)

func CalcuateWasteByNamespace[T ResourceInfo](nsresourceinfo NamespaceResourceInfo[T]) float64 {
	sum := float64(0)
	for _, unitresinfo := range nsresourceinfo.UnitResourceInfoLists {
		sum += CalcuateWasteByUnit(unitresinfo.PodResourceInfoLists)
	}
	return sum
}

/*
func CalcuateWasteByNamespace(resourceinfo interface{}) float64 {
	sum := float64(0)
	switch t := resourceinfo.(type) {
	case NamespaceCpuInfo:
		for _, cpuinfo := range t.CpuInfoLists {
			for _, podcpuinfo := range cpuinfo.PodCpuInfoLists {
				for _, containercpuinfo := range podcpuinfo.ContainerInfoLists {
					sum += CalcuateWaste(containercpuinfo)
				}
			}
		}

	case NamespaceMemoryInfo:
		for _, memoryinfo := range t.MemoryInfoLists {
			for _, podmemoryinfo := range memoryinfo.PodMemoryInfoLists {
				for _, containermemoryinfo := range podmemoryinfo.ContainerInfoLists {
					sum += CalcuateWaste(containermemoryinfo)
				}
			}
		}

	default:
		return 0
	}
	return sum
}
*/

func CalcuateWasteByUnit[T ResourceInfo](podresourceinfomap map[string]PodResourceInfo[T]) float64 {
	sum := float64(0)
	for _, resourceinfo := range podresourceinfomap {
		for _, containerinfo := range resourceinfo.ContainerInfoLists {
			sum += CalcuateWaste(containerinfo)
		}
	}
	return sum
}

func CalcuateWaste(resourceinfo ResourceInfo) float64 {
	var count float64
	request := resourceinfo.GetRequest()
	count = (&request).AsApproximateFloat64() - resourceinfo.GetUsage()
	if count < 0 {
		count = 0
	}
	return count
}

func GetSuggestedResourceRequest[T ResourceInfo](unitresource UnitResourceInfo[T]) map[string]float64 {
	suggestedrequest := make(map[string]float64)
	for containername, maxresusage := range unitresource.ContainerMaxResourceUsage {
		suggestedrequest[containername] = maxresusage
	}
	for _, podresinfo := range unitresource.PodResourceInfoLists {
		for containername, containerinfo := range podresinfo.ContainerInfoLists {

			req := containerinfo.GetRequest()
			switch any(unitresource).(type) {
			//对于cpu,因为cpu为可压缩资源，如果请求值小于资源最大值，则建议请求值为请求值，否则建议请求值为资源最大值
			case UnitResourceInfo[*ContainerCpuResourceInfo]:
				if req.AsApproximateFloat64() < suggestedrequest[containername] {
					suggestedrequest[containername] = req.AsApproximateFloat64()
				}
				// 对于内存，请求值直接使用资源使用最大值
			}

		}
	}
	return suggestedrequest
}

// GetSuggestedMemoryLimit calculates the suggested memory limit for each container in a pod.
func GetSuggestedMemoryLimit(unitmeminfo UnitMemoryResourceInfo) map[string]float64 {
	suggestedmemorylimit := make(map[string]float64)

	// the podmeminfo.ContainerMaxResourceUsage use the container name as key, it can replace ContainerMaxMemoryUsageMap
	for containername, maxmemoryusage := range unitmeminfo.ContainerMaxResourceUsage {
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
func GetSuggestedCpuLimit(unitcpuinfo UnitCpuResourceInfo) map[string]float64 {
	suggestedcpulimitmap := make(map[string]float64)
	suggestedcpurequestmap := GetSuggestedResourceRequest(unitcpuinfo.UnitResourceInfo)
	for _, podcpuinfo := range unitcpuinfo.PodResourceInfoLists {
		for containername, containercpuinfo := range podcpuinfo.ContainerInfoLists {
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
	}
	return suggestedcpulimitmap
}

func SortByNamespaceResourceWaste[T ResourceInfo](nsresinfolist []NamespaceResourceInfo[T]) []NamespaceResourceInfo[T] {
	sort.Slice(nsresinfolist, func(i, j int) bool {
		return CalcuateWasteByNamespace(nsresinfolist[i]) > CalcuateWasteByNamespace(nsresinfolist[j])
	})
	return nsresinfolist
}
