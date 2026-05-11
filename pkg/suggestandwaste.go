package pkg

import (
	"fmt"
	"log"
	"math"
	"sort"
)

func CalcuateWasteByUnit[T ResourceInfo](podresourceinfomap map[string]PodResourceInfo[T]) float64 {
	sum := float64(0)
	for podname, resourceinfo := range podresourceinfomap {
		podwaste := float64(0)
		for _, containerinfo := range resourceinfo.ContainerInfoLists {
			podwaste += CalcuateWaste(containerinfo)
		}
		log.Printf("for pod %s the waste resource is: %f\n", podname, podwaste)
		sum += podwaste
	}
	return sum
}

// 这里是将请求值与使用值进行对比，计算浪费的资源量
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

// GetHumanReadableMemoryRequest converts memory request values to human-readable strings.
func GetHumanReadableMemoryRequest(memrequest map[string]float64) map[string]string {
	humanreadablecpureq := make(map[string]string)
	for containername, suggestedmemreq := range memrequest {
		humanreadablecpureq[containername] = ByteCountIEC(int64(suggestedmemreq * 1.2))
	}
	return humanreadablecpureq
}

func ByteCountIEC(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB",
		float64(b)/float64(div), "KMGTPE"[exp])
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
func GetSuggestedCpuLimit(unitcpuinfo UnitCpuResourceInfo) map[string]int64 {
	suggestedcpulimitmap := make(map[string]int64)
	suggestedcpurequestmap := GetSuggestedResourceRequest(unitcpuinfo.UnitResourceInfo)
	for _, podcpuinfo := range unitcpuinfo.PodResourceInfoLists {
		for containername, containercpuinfo := range podcpuinfo.ContainerInfoLists {
			suggestedcpurequest := suggestedcpurequestmap[containername]
			onehundredtimescpurequest := suggestedcpurequest * 100
			if onehundredtimescpurequest >= 24 {
				onehundredtimescpurequest = 24
			}
			if int64(onehundredtimescpurequest) > containercpuinfo.Limit.Value() {
				if int64(math.Ceil(onehundredtimescpurequest)) == 0 {
					suggestedcpulimitmap[containername] = 1
					continue
				}
				suggestedcpulimitmap[containername] = int64(math.Ceil(onehundredtimescpurequest))
			} else {
				if int64(math.Ceil(containercpuinfo.Limit.AsApproximateFloat64())) == 0 {
					suggestedcpulimitmap[containername] = 1
					continue
				}
				suggestedcpulimitmap[containername] = int64(math.Ceil(containercpuinfo.Limit.AsApproximateFloat64()))
			}
		}
	}
	return suggestedcpulimitmap
}

// func GetWasteCpuByUnit[T ResourceInfo](wasteresinfounitlists []UnitResourceInfo[T], wastetopn int, filtered bool) CpuByUnit {
// 	wastecpuinfounitlistsTyped := make([]UnitResourceInfo[*ContainerCpuResourceInfo], len(wasteresinfounitlists))
// 	for i, wasteunitresinfo := range wasteresinfounitlists {
// 		wasteunitcpuinfo := &UnitResourceInfo[*ContainerCpuResourceInfo]{
// 			WorkLoad: WorkLoad{
// 				Name:      wasteunitresinfo.Name,
// 				Type:      wasteunitresinfo.Type,
// 				Namespace: wasteunitresinfo.Namespace,
// 			},
// 			ContainerMaxResourceUsage: wasteunitresinfo.ContainerMaxResourceUsage,
// 			Wasted:                    wasteunitresinfo.Wasted,
// 		}
// 		podcpuinfomap := make(map[string]PodResourceInfo[*ContainerCpuResourceInfo])
// 		podcpuinfo := PodResourceInfo[*ContainerCpuResourceInfo]{}
// 		for podname, podresinfo := range wasteunitresinfo.PodResourceInfoLists {
// 			containercpuinfomap := make(map[string]*ContainerCpuResourceInfo)
// 			for containername, containerresinfo := range podresinfo.ContainerInfoLists {
// 				containercpuinfo := &ContainerCpuResourceInfo{
// 					ContainerResourceInfo: ContainerResourceInfo[*ContainerCpuResourceInfo]{
// 						Request: containerresinfo.GetRequest(),
// 						Limit:   containerresinfo.GetLimit(),
// 						Usage:   containerresinfo.GetUsage(),
// 					},
// 				}
// 				containercpuinfomap[containername] = containercpuinfo

// 			}
// 			podcpuinfo.ContainerInfoLists = containercpuinfomap
// 			podcpuinfomap[podname] = podcpuinfo
// 		}
// 		wasteunitcpuinfo.PodResourceInfoLists = podcpuinfomap
// 		wastecpuinfounitlistsTyped[i] = *wasteunitcpuinfo
// 	}
// 	sort.Slice(wastecpuinfounitlistsTyped, func(i, j int) bool {
// 		return wastecpuinfounitlistsTyped[i].Wasted > wastecpuinfounitlistsTyped[j].Wasted
// 	})
// 	if filtered {
// 		return CpuByUnit{
// 			ResourceByUnit: ResourceByUnit[*ContainerCpuResourceInfo]{ // Use ResourceByUnit directly
// 				//Filename:         byunitfilename,
// 				ResourceInfoList: wastecpuinfounitlistsTyped[:wastetopn],
// 			},
// 		}
// 	} else {
// 		return CpuByUnit{
// 			ResourceByUnit: ResourceByUnit[*ContainerCpuResourceInfo]{ // Use ResourceByUnit directly
// 				//Filename:         byunitfilename,
// 				ResourceInfoList: wastecpuinfounitlistsTyped,
// 			},
// 		}
// 	}
// }

// func GetWasteMemoryByUnit[T ResourceInfo](wasteresinfounitlists []UnitResourceInfo[T], wastetopn int, filtered bool) MemoryByUnit {
// 	wastememoryinfounitlistsTyped := make([]UnitResourceInfo[*ContainerMemoryResourceInfo], len(wasteresinfounitlists))
// 	for i, wasteunitresinfo := range wasteresinfounitlists {
// 		wasteunitmemoryinfo := &UnitResourceInfo[*ContainerMemoryResourceInfo]{
// 			WorkLoad: WorkLoad{
// 				Name:      wasteunitresinfo.Name,
// 				Type:      wasteunitresinfo.Type,
// 				Namespace: wasteunitresinfo.Namespace,
// 			},
// 			ContainerMaxResourceUsage: wasteunitresinfo.ContainerMaxResourceUsage,
// 			Wasted:                    wasteunitresinfo.Wasted,
// 		}
// 		podmemoryinfomap := make(map[string]PodResourceInfo[*ContainerMemoryResourceInfo])
// 		podmemoryinfo := PodResourceInfo[*ContainerMemoryResourceInfo]{}
// 		for podname, podresinfo := range wasteunitresinfo.PodResourceInfoLists {
// 			containermemoryinfomap := make(map[string]*ContainerMemoryResourceInfo)
// 			for containername, containerresinfo := range podresinfo.ContainerInfoLists {
// 				containermemoryinfo := &ContainerMemoryResourceInfo{
// 					ContainerResourceInfo: ContainerResourceInfo[*ContainerMemoryResourceInfo]{
// 						Request: containerresinfo.GetRequest(),
// 						Limit:   containerresinfo.GetLimit(),
// 						Usage:   containerresinfo.GetUsage(),
// 					},
// 				}
// 				containermemoryinfomap[containername] = containermemoryinfo

// 			}
// 			podmemoryinfo.ContainerInfoLists = containermemoryinfomap
// 			podmemoryinfomap[podname] = podmemoryinfo
// 		}
// 		wasteunitmemoryinfo.PodResourceInfoLists = podmemoryinfomap
// 		wastememoryinfounitlistsTyped[i] = *wasteunitmemoryinfo
// 	}

// 	sort.Slice(wastememoryinfounitlistsTyped, func(i, j int) bool {
// 		return wastememoryinfounitlistsTyped[i].Wasted > wastememoryinfounitlistsTyped[j].Wasted
// 	})
// 	if filtered {
// 		return MemoryByUnit{
// 			ResourceByUnit: ResourceByUnit[*ContainerMemoryResourceInfo]{
// 				//Filename:         byunitfilename,
// 				ResourceInfoList: wastememoryinfounitlistsTyped[:wastetopn],
// 			},
// 		}
// 	} else {
// 		return MemoryByUnit{
// 			ResourceByUnit: ResourceByUnit[*ContainerMemoryResourceInfo]{
// 				//Filename:         byunitfilename,
// 				ResourceInfoList: wastememoryinfounitlistsTyped,
// 			},
// 		}
// 	}

// }

func SortByUnitResourceWaste[T ResourceInfo](wasteresinfounitlists []UnitResourceInfo[T], filtered bool, wastetopn int) []UnitResourceInfo[T] {
	sort.Slice(wasteresinfounitlists, func(i, j int) bool {
		return wasteresinfounitlists[i].Wasted > wasteresinfounitlists[j].Wasted
	})
	if filtered {
		return wasteresinfounitlists[:wastetopn]
	} else {
		return wasteresinfounitlists
	}
}

func GenerateCpuWastedAndSuggestedValues[T ResourceInfo](unitres UnitResourceInfo[T]) (map[string]string, map[string]string, string, error) {
	suggestedresrequestmap := GetHumanReadableCpuRequest(GetSuggestedResourceRequest(unitres))
	suggestreslimitmap := make(map[string]string)
	newPodCpuResourceInfoMap := make(map[string]PodResourceInfo[*ContainerCpuResourceInfo])
	var unitwasted string

	// convert unitres to UnitCpuResourceInfo
	//unitCpuRes := UnitCpuResourceInfo{UnitResourceInfo: unitres}
	for podname, podresinfo := range unitres.PodResourceInfoLists {

		// Create a new ContainerInfoLists map with the correct type

		newContainerInfoLists := make(map[string]*ContainerCpuResourceInfo)
		for containerName, containerInfo := range podresinfo.ContainerInfoLists {
			// Perform the type assertion
			if cpuInfo, ok := any(containerInfo).(*ContainerCpuResourceInfo); ok {
				newContainerInfoLists[containerName] = cpuInfo
			} else {
				return suggestedresrequestmap, nil, "", fmt.Errorf("unexpected type: %T, expected *ContainerCpuResourceInfo", containerInfo)
			}

			// Create a new PodResourceInfo with the correctly typed ContainerInfoLists
			newPodCpuResourceInfoMap[podname] = PodResourceInfo[*ContainerCpuResourceInfo]{ContainerInfoLists: newContainerInfoLists}
		}
	}

	// Create a new UnitResourceInfo with the correctly typed PodResourceInfoLists
	unitRes := UnitCpuResourceInfo{UnitResourceInfo: UnitResourceInfo[*ContainerCpuResourceInfo]{PodResourceInfoLists: newPodCpuResourceInfoMap, ContainerMaxResourceUsage: unitres.ContainerMaxResourceUsage}}
	unitwasted = fmt.Sprintf("%f", CalcuateWasteByUnit(unitres.PodResourceInfoLists))
	suggestedlimitmapfloat64 := GetSuggestedCpuLimit(unitRes)
	for containername, suggestedcpulimit := range suggestedlimitmapfloat64 {
		suggestreslimitmap[containername] = fmt.Sprintf("%d", suggestedcpulimit)
	}

	return suggestedresrequestmap, suggestreslimitmap, unitwasted, nil

}

func GenerateMemoryWastedAndSuggestedValues[T ResourceInfo](unitres UnitResourceInfo[T]) (map[string]string, map[string]string, string, error) {

	unitwasted := ByteCountIEC(int64(CalcuateWasteByUnit(unitres.PodResourceInfoLists)))
	suggestedresrequestmap := GetHumanReadableMemoryRequest(GetSuggestedResourceRequest(unitres))

	suggestreslimitmap := suggestedresrequestmap
	// Create a new ContainerInfoLists map with the correct type
	// newContainerInfoLists := make(map[string]*ContainerMemoryResourceInfo)
	// for containerName, containerInfo := range podResInfo.ContainerInfoLists {
	// 	// Perform the type assertion
	// 	if memInfo, ok := any(containerInfo).(*ContainerMemoryResourceInfo); ok {
	// 		newContainerInfoLists[containerName] = memInfo
	// 	} else {
	// 		return suggestedresrequestmap, nil, "", fmt.Errorf("unexpected type: %T, expected *ContainerMemoryResourceInfo", containerInfo)
	// 	}
	// }
	return suggestedresrequestmap, suggestreslimitmap, unitwasted, nil
}
