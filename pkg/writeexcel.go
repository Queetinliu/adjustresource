package pkg

import (
	"fmt"
	"os"

	"github.com/xuri/excelize/v2"
)

const (
	excelpath = "/root/k8scpuadjust"
)

type ResourceByNameSpace[T ResourceInfo] struct {
	Filename         string
	ResourceInfoList []NamespaceResourceInfo[T]
}

type CpuByNameSpace struct {
	ResourceByNameSpace[*ContainerCpuResourceInfo]
}

type MemoryByNameSpace struct {
	ResourceByNameSpace[*ContainerMemoryResourceInfo]
}

type ResourceByUnit[T ResourceInfo] struct {
	Filename         string
	ResourceInfoList []UnitResourceInfo[T]
}

type CpuByUnit struct {
	ResourceByUnit[*ContainerCpuResourceInfo]
}

type MemoryByUnit struct {
	ResourceByUnit[*ContainerMemoryResourceInfo]
}

/*
type CpuByNameSpace struct {
	Filename    string
	CpuInfoList []NamespaceCpuInfo
}

type MemoryByNameSpace struct {
	Filename       string
	MemoryInfoList []NamespaceMemoryInfo
}

type MemoryByUnit struct {
	Filename       string
	MemoryInfoList []WasteMemoryInfoUnit
}

type CpuByUnit struct {
	Filename    string
	CpuInfoList []WasteCpuInfoUnit
}
*/

type WriteExceler[T ResourceInfo] interface {
	WriteExcel() error
}

func PrepareExcel() (*excelize.File, int, error) {
	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Println(err)
		}
	}()
	// Create a new sheet.
	index, err := f.NewSheet("Sheet1")
	if err != nil {
		return nil, 0, err
	}
	return f, index, nil
}

func SaveExcel(f *excelize.File, index int, filename string) error {
	// Set active sheet of the workbook.
	f.SetActiveSheet(index)

	// check if the  excel path is exist
	// if not, create it
	if _, err := os.Stat(excelpath); os.IsNotExist(err) {
		err = os.Mkdir(excelpath, 0755)
		if err != nil {
			return err
		}
	}

	err := f.SaveAs(fmt.Sprintf("%s/%s", excelpath, filename))
	if err != nil {
		return err
	}
	return nil

}

func (nsres *ResourceByNameSpace[T]) WriteExcel() error {
	f, index, err := PrepareExcel()
	if err != nil {
		return err
	}
	switch any(nsres.ResourceInfoList).(type) {
	case []NamespaceResourceInfo[*ContainerCpuResourceInfo]:
		err = WriteExcelHeaderForCpu(f)
		if err != nil {
			return err
		}
	case []NamespaceResourceInfo[*ContainerMemoryResourceInfo]:
		err = WriteExcelHeaderForMemory(f)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("the resource type is not supported")
	}

	count := 2
	//for _, namespaceinfo := range nsres.ResourceInfoList {
	//	for _, unitinfo := range namespaceinfo.UnitResourceInfoLists {
	//		count, err = WriteContent[T](f, unitinfo.Name, unitinfo.Namespace, unitinfo.PodResourceInfoLists, count)
	//		if err!= nil {
	//			return err
	for _, namespaceinfo := range nsres.ResourceInfoList {
		for _, unitinfo := range namespaceinfo.UnitResourceInfoLists {
			count, err = WriteContent(f, unitinfo.Name, unitinfo.Namespace, unitinfo.PodResourceInfoLists, count)
			if err != nil {
				return err
			}
		}
	}
	err = SaveExcel(f, index, nsres.Filename)
	if err != nil {
		return err
	}
	return nil
}
func (cpunsres *CpuByNameSpace) WriteExcel() error {
	return cpunsres.ResourceByNameSpace.WriteExcel()
}
func (memnsres *MemoryByNameSpace) WriteExcel() error {
	return memnsres.ResourceByNameSpace.WriteExcel()

}

/*
func (cpuns *CpuByNameSpace) WriteExcel() error {
	f, index, err := PrepareExcel()
	if err != nil {
		return err
	}
	err = WriteExcelHeaderForCpu(f)
	if err != nil {
		return err
	}
	count := 2
	for _, namespacecpuinfo := range cpuns.CpuInfoList {
		for _, deploymentcpuinfo := range namespacecpuinfo.CpuInfoLists {
			count, err = WriteContentForCpu(f, namespacecpuinfo.Name, deploymentcpuinfo.Name, deploymentcpuinfo.PodCpuInfoLists, count)
			if err != nil {
				return err
			}
		}
		for _, statefulsetcpuinfo := range namespacecpuinfo.CpuInfoLists {
			count, err = WriteContentForCpu(f, namespacecpuinfo.Name, statefulsetcpuinfo.Name, statefulsetcpuinfo.PodCpuInfoLists, count)
			if err != nil {
				return err
			}
		}
	}
	err = SaveExcel(f, index, cpuns.Filename)
	if err != nil {
		return err
	}
	return nil
}

func (memns *MemoryByNameSpace) WriteExcel() error {
	f, index, err := PrepareExcel()
	if err != nil {
		return err
	}
	err = WriteExcelHeaderForMemory(f)
	if err != nil {
		return err
	}
	count := 2
	for _, namespacememoryinfo := range memns.MemoryInfoList {
		for _, deploymentmemoryinfo := range namespacememoryinfo.MemoryInfoLists {
			count, err = WriteContentForMemory(f, namespacememoryinfo.Name, deploymentmemoryinfo.Name, deploymentmemoryinfo.PodMemoryInfoLists, count)
			if err != nil {
				return err
			}
		}
		for _, statefulsetmemoryinfo := range namespacememoryinfo.MemoryInfoLists {
			count, err = WriteContentForMemory(f, namespacememoryinfo.Name, statefulsetmemoryinfo.Name, statefulsetmemoryinfo.PodMemoryInfoLists, count)
			if err != nil {
				return err
			}

		}
	}
	err = SaveExcel(f, index, memns.Filename)
	if err != nil {
		return err
	}
	return nil

}
*/

func (unitres *ResourceByUnit[T]) WriteExcel() error {
	f, index, err := PrepareExcel()
	if err != nil {
		return err
	}
	switch any(unitres.ResourceInfoList).(type) {
	case []UnitResourceInfo[*ContainerCpuResourceInfo]:
		err = WriteExcelHeaderForCpu(f)
		if err != nil {
			return err
		}
	case []UnitResourceInfo[*ContainerMemoryResourceInfo]:
		err = WriteExcelHeaderForMemory(f)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("the resource type is not supported")
	}
	count := 2
	for _, wastecpuinfounit := range unitres.ResourceInfoList {
		count, err = WriteContent(f, wastecpuinfounit.Name, wastecpuinfounit.Namespace, wastecpuinfounit.PodResourceInfoLists, count)
		if err != nil {
			return err
		}
	}
	err = SaveExcel(f, index, unitres.Filename)
	if err != nil {
		return err
	}
	return nil
}
func (cpuunit *CpuByUnit) WriteExcel() error {
	return cpuunit.ResourceByUnit.WriteExcel()

	//return cpuunit.WriteExcel()
}
func (memunit *MemoryByUnit) WriteExcel() error {
	return memunit.ResourceByUnit.WriteExcel()
}

/*

func (cpuunit *CpuByUnit) WriteExcel() error {
	f, index, err := PrepareExcel()
	if err != nil {
		return err
	}
	err = WriteExcelHeaderForCpu(f)
	if err != nil {
		return err
	}
	count := 2
	for _, wastecpuinfounit := range cpuunit.ResourceInfoList {
		count, err = WriteContentForCpu(f, wastecpuinfounit.Name, wastecpuinfounit.SubjectName, wastecpuinfounit.PodCpuInfoLists, count)
		if err != nil {
			return err
		}
	}
	err = SaveExcel(f, index, cpuunit.Filename)
	if err != nil {
		return err
	}
	return nil
}

func (memunit *MemoryByUnit) WriteExcel() error {
	f, index, err := PrepareExcel()
	if err != nil {
		return err
	}
	err = WriteExcelHeaderForMemory(f)
	if err != nil {
		return err
	}
	count := 2
	for _, wastememoryinfounit := range memunit.ResourceInfoList {
		count, err = WriteContentForMemory(f, wastememoryinfounit.Name, wastememoryinfounit.SubjectName, wastememoryinfounit.PodMemoryInfoLists, count)
		if err != nil {
			return err
		}
	}
	err = SaveExcel(f, index, memunit.Filename)
	if err != nil {
		return err
	}
	return nil
}
*/

type CellValue struct {
	Cell  string
	Value interface{}
}

var (
	cpuheaders = []CellValue{
		{
			Cell:  "A1",
			Value: "ID",
		},
		{
			Cell:  "B1",
			Value: "NameSpace",
		},
		{
			Cell:  "C1",
			Value: "Name",
		},
		{
			Cell:  "D1",
			Value: "ContainerName",
		},
		{
			Cell:  "E1",
			Value: "CurrentCpuReq",
		},
		{
			Cell:  "F1",
			Value: "SuggestedCpuReq",
		},
		{
			Cell:  "G1",
			Value: "CurrentCpuLimit",
		},
		{
			Cell:  "H1",
			Value: "SuggestedCpuLimit",
		},
		{
			Cell:  "I1",
			Value: "WastedCpu",
		},
	}
	memoryheaders = []CellValue{
		{
			Cell:  "A1",
			Value: "ID",
		},
		{
			Cell:  "B1",
			Value: "NameSpace",
		},
		{
			Cell:  "C1",
			Value: "Name",
		},
		{
			Cell:  "D1",
			Value: "ContainerName",
		},
		{
			Cell:  "E1",
			Value: "CurrentMemReq",
		},
		{
			Cell:  "F1",
			Value: "SuggestedMemReq",
		},
		{
			Cell:  "G1",
			Value: "CurrentMemLimit",
		},
		{
			Cell:  "H1",
			Value: "SuggestedMemLimit",
		},
		{
			Cell:  "I1",
			Value: "WastedMemory",
		},
	}
)

func WriteExcelHeader(file *excelize.File, headers []CellValue) error {
	for _, cellvalue := range headers {
		err := file.SetCellValue("Sheet1", cellvalue.Cell, cellvalue.Value)
		if err != nil {
			return err
		}
	}
	return nil

}

func WriteExcelHeaderForCpu(file *excelize.File) error {
	return WriteExcelHeader(file, cpuheaders)
}
func WriteExcelHeaderForMemory(file *excelize.File) error {
	return WriteExcelHeader(file, memoryheaders)
}

func WriteContent[T ResourceInfo](file *excelize.File, namespace, subjectname string, podresourceinfomap map[string]PodResourceInfo[T], count int) (int, error) {

	for _, podresinfo := range podresourceinfomap {
		var suggestedresrequestmap = make(map[string]string)
		suggestreslimitmap := make(map[string]float64)
		switch any(podresinfo).(type) {
		case PodResourceInfo[*ContainerCpuResourceInfo]:
			// Create a new map with the correct type
			newPodResourceInfoMap := make(map[string]PodResourceInfo[*ContainerCpuResourceInfo])
			for podName, podResInfo := range podresourceinfomap {
				// Create a new ContainerInfoLists map with the correct type
				newContainerInfoLists := make(map[string]*ContainerCpuResourceInfo)
				for containerName, containerInfo := range podResInfo.ContainerInfoLists {
					// Perform the type assertion
					if cpuInfo, ok := any(containerInfo).(*ContainerCpuResourceInfo); ok {
						newContainerInfoLists[containerName] = cpuInfo
					} else {
						return count, fmt.Errorf("unexpected type: %T, expected *ContainerCpuResourceInfo", containerInfo)
					}
				}
				// Create a new PodResourceInfo with the correctly typed ContainerInfoLists
				newPodResourceInfoMap[podName] = PodResourceInfo[*ContainerCpuResourceInfo]{ContainerInfoLists: newContainerInfoLists}
			}
			// Create a new UnitResourceInfo with the correctly typed PodResourceInfoLists
			unitRes := UnitResourceInfo[*ContainerCpuResourceInfo]{PodResourceInfoLists: newPodResourceInfoMap}
			suggestedresrequestmap = GetHumanReadableCpuRequest(GetSuggestedResourceRequest(unitRes))
			suggestreslimitmap = GetSuggestedCpuLimit(UnitCpuResourceInfo{UnitResourceInfo: unitRes})
		case PodResourceInfo[*ContainerMemoryResourceInfo]:
			newPodResourceInfoMap := make(map[string]PodResourceInfo[*ContainerMemoryResourceInfo])
			for podName, podResInfo := range podresourceinfomap {
				// Create a new ContainerInfoLists map with the correct type
				newContainerInfoLists := make(map[string]*ContainerMemoryResourceInfo)
				for containerName, containerInfo := range podResInfo.ContainerInfoLists {
					// Perform the type assertion
					if memInfo, ok := any(containerInfo).(*ContainerMemoryResourceInfo); ok {
						newContainerInfoLists[containerName] = memInfo
					} else {
						return count, fmt.Errorf("unexpected type: %T, expected *ContainerCpuResourceInfo", containerInfo)
					}
				}
				// Create a new PodResourceInfo with the correctly typed ContainerInfoLists
				newPodResourceInfoMap[podName] = PodResourceInfo[*ContainerMemoryResourceInfo]{ContainerInfoLists: newContainerInfoLists}
			}
			// No type assertion needed here, as the type is already correct
			unitRes := UnitResourceInfo[*ContainerMemoryResourceInfo]{PodResourceInfoLists: newPodResourceInfoMap}
			suggestedresrequestmap = GetHumanReadableMemoryRequest(GetSuggestedResourceRequest(unitRes))

		default:
			return count, fmt.Errorf("unsupported resource type: %T", podresinfo)
		}
		// 基于container，如果基于containerinfolists,在多副本时数据重复
		for containername := range podresinfo.ContainerInfoLists {

			cellvaluelists := []CellValue{
				{
					Cell:  fmt.Sprintf("A%d", count),
					Value: count - 1,
				},
				{
					Cell:  fmt.Sprintf("B%d", count),
					Value: namespace,
				},
				{
					Cell:  fmt.Sprintf("C%d", count),
					Value: subjectname,
				},
				{
					Cell:  fmt.Sprintf("D%d", count),
					Value: containername,
				},
				{
					Cell:  fmt.Sprintf("E%d", count),
					Value: podresinfo.ContainerInfoLists[containername].GetRequest(),
				},
				{
					Cell:  fmt.Sprintf("F%d", count),
					Value: suggestedresrequestmap[containername],
				},
				{
					Cell:  fmt.Sprintf("G%d", count),
					Value: podresinfo.ContainerInfoLists[containername].GetLimit(),
				},
				{
					Cell: fmt.Sprintf("I%d", count),
					// Convert podcpuinfomap to map[string]PodResourceInfo[*ContainerCpuResourceInfo]
					Value: CalcuateWasteByUnit(podresourceinfomap),
				},
			}
			if _, ok := any(podresinfo).(PodResourceInfo[*ContainerCpuResourceInfo]); ok {
				cellvaluelists = append(cellvaluelists, CellValue{Cell: fmt.Sprintf("H%d", count), Value: suggestreslimitmap[containername]})
			}

			for _, cellvalue := range cellvaluelists {
				err := file.SetCellValue("Sheet1", cellvalue.Cell, cellvalue.Value)
				if err != nil {
					return count, err
				}

			}
			count++

		}
		//break
	}
	return count, nil

}

/*
func WriteContentForCpu(file *excelize.File, namespace, subjectname string, podcpuinfomap map[string]PodCpuInfo, count int) (int, error) {
	for _, podcpuinfo := range podcpuinfomap {
		suggestedcpurequestmap := GetHumanReadableCpuRequest(GetSuggestedResourceRequest(podcpuinfo))
		suggestcpulimitmap := GetSuggestedCpuLimit(podcpuinfo)
		podResourceInfoMap := make(map[string]PodResourceInfo[*ContainerCpuResourceInfo])
		for k, v := range podcpuinfomap {
			podResourceInfoMap[k] = v.PodResourceInfo
		}
		// 基于container，如果基于containerinfolists,在多副本时数据重复
		for containername := range podcpuinfo.ContainerInfoLists {

			cellvaluelists := []CellValue{
				{
					Cell:  fmt.Sprintf("A%d", count),
					Value: count - 1,
				},
				{
					Cell:  fmt.Sprintf("B%d", count),
					Value: namespace,
				},
				{
					Cell:  fmt.Sprintf("C%d", count),
					Value: subjectname,
				},
				{
					Cell:  fmt.Sprintf("D%d", count),
					Value: containername,
				},
				{
					Cell:  fmt.Sprintf("E%d", count),
					Value: podcpuinfo.ContainerInfoLists[containername].Request,
				},
				{
					Cell:  fmt.Sprintf("F%d", count),
					Value: suggestedcpurequestmap[containername],
				},
				{
					Cell:  fmt.Sprintf("G%d", count),
					Value: podcpuinfo.ContainerInfoLists[containername].Limit,
				},
				{
					Cell:  fmt.Sprintf("H%d", count),
					Value: suggestcpulimitmap[containername],
				},
				{
					Cell: fmt.Sprintf("I%d", count),
					// Convert podcpuinfomap to map[string]PodResourceInfo[*ContainerCpuResourceInfo]
					Value: CalcuateWasteByUnit(podResourceInfoMap),
				},
			}

			for _, cellvalue := range cellvaluelists {
				err := file.SetCellValue("Sheet1", cellvalue.Cell, cellvalue.Value)
				if err != nil {
					return count, err
				}

			}
			count++

		}
		break
	}
	return count, nil
}

func WriteContentForMemory(file *excelize.File, namespace, subjectname string, podmemoryinfomap map[string]PodMemoryInfo, count int) (int, error) {
	for _, podmemoryinfo := range podmemoryinfomap {
		//suggestedcpulimit, err := GetSuggestedCpuLimit(containercpuinfo)
		//if err!= nil {
		//	return err
		//}
		suggestedmemoryrequestmap := GetHumanReadableMemoryRequest(GetSuggestedResourceRequest(podmemoryinfo))
		suggestmemorylimitmap := GetSuggestedMemoryLimit(podmemoryinfo)
		// 基于container，如果基于containerinfolists,在多副本时数据重复
		for containername := range podmemoryinfo.ContainerInfoLists {
			podResourceInfoMap := make(map[string]PodResourceInfo[*ContainerMemoryResourceInfo])
			for k, v := range podmemoryinfomap {
				podResourceInfoMap[k] = v.PodResourceInfo
			}
			cellvaluelists := []CellValue{
				{
					Cell:  fmt.Sprintf("A%d", count),
					Value: count - 1,
				},
				{
					Cell:  fmt.Sprintf("B%d", count),
					Value: namespace,
				},
				{
					Cell:  fmt.Sprintf("C%d", count),
					Value: subjectname,
				},
				{
					Cell:  fmt.Sprintf("D%d", count),
					Value: containername,
				},
				{
					Cell:  fmt.Sprintf("E%d", count),
					Value: podmemoryinfo.ContainerInfoLists[containername].Request,
				},
				{
					Cell:  fmt.Sprintf("F%d", count),
					Value: suggestedmemoryrequestmap[containername],
				},
				{
					Cell:  fmt.Sprintf("G%d", count),
					Value: podmemoryinfo.ContainerInfoLists[containername].Limit,
				},
				{
					Cell:  fmt.Sprintf("H%d", count),
					Value: suggestmemorylimitmap[containername],
				},
				{
					Cell: fmt.Sprintf("I%d", count),
					// Convert podmemoryinfomap to map[string]PodResourceInfo[*ContainerMemoryResourceInfo]

					Value: CalcuateWasteByUnit(podResourceInfoMap),
				},
			}
			for _, cellvalue := range cellvaluelists {
				err := file.SetCellValue("Sheet1", cellvalue.Cell, cellvalue.Value)
				if err != nil {
					return count, err
				}

			}
			count++
		}
		break
	}
	return count, nil
}
*/
