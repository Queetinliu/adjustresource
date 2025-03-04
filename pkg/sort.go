package pkg

import (
	//"fmt"
	//"math"
	"math"
	"sort"
	//"strconv"
	//"strings"
	"github.com/rs/zerolog/log"
)

/*
	func CalcuateCpuWasteByNamespce(nscpuinfo NamespaceCpuInfo) float64 {
		count := float64(0)
		for _, deploymentcpuinfo := range nscpuinfo.DeploymentCpuInfoLists {
			for _, containercpuinfo := range deploymentcpuinfo.ContainerCpuInfoLists {
				count += float64(deploymentcpuinfo.PodsNumber) * CalcuateCpuWaste(containercpuinfo)
			}
		}
		for _, statefulsetcpuinfo := range nscpuinfo.StateFulSetCpuInfoLists {
			for _, containercpuinfo := range statefulsetcpuinfo.ContainerCpuInfoLists {
				count += float64(statefulsetcpuinfo.PodsNumber) * CalcuateCpuWaste(containercpuinfo)
			}

		}
		return count
	}
*/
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

func CalcuateCpuWasteByUnit(cpuinfounit WasteCpuInfoUnit) float64 {
	count := float64(0)
	for _, podcpuinfo := range cpuinfounit.PodCpuInfoLists {
		for _, containercpuinfo := range podcpuinfo.ContainerCpuInfoLists {
			count += CalcuateCpuWaste(containercpuinfo)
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
		log.Debug().Msgf("the original suggested cpu request is %f,one hundred times cpu request is %f", suggestedcpurequest, onehundredtimescpurequest)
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
	// get the suggested cpu request

	// get the suggested cpu request 100 times
	//suggestedcpurequestvaluestring := strings.Replace(suggestedcpurequest, "m", "", 1)
	//suggestedcpurequestvalue, err := strconv.Atoi(suggestedcpurequestvaluestring)
	//if err != nil {
	//	return "", err
	//}

	// compare the onehundredtimescpurequest with the limit cpu

}

func SortByNamespaceCpuWaste(nscpuinfolist []NamespaceCpuInfo) []NamespaceCpuInfo {
	sort.Slice(nscpuinfolist, func(i, j int) bool {
		return CalcuateCpuWasteByNamespce(nscpuinfolist[i]) > CalcuateCpuWasteByNamespce(nscpuinfolist[j])
	})
	return nscpuinfolist
}

/*
func GetWasteCpuInfoUnitList(nscpuinfolist []NamespaceCpuInfo) []WasteCpuInfoUnit {
	wastecpuinfounitlists := make([]WasteCpuInfoUnit, 0)
	for _, nscpuinfo := range nscpuinfolist {
		wastecpuinfounitlists = append(wastecpuinfounitlists, CalcuateCpuWasteByUnit(nscpuinfo)...)
	}
	sort.Slice(wastecpuinfounitlists, func(i, j int) bool {
		return wastecpuinfounitlists[i].WasteCpu > wastecpuinfounitlists[j].WasteCpu
	})
	return wastecpuinfounitlists
}
*/
