package pkg

import (
	"fmt"
	"os"
	"sort"

	//"github.com/rs/zerolog/log"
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

type WriteExceler[T ResourceInfo] interface {
	WriteExcel() error
}

var columnwidth = make(map[string]int)

func init() {
	columnwidth["A"] = 5
	columnwidth["B"] = 14
	columnwidth["C"] = 32
	columnwidth["D"] = 32
	columnwidth["E"] = 14
	columnwidth["F"] = 16
	columnwidth["G"] = 16
	columnwidth["H"] = 18
	columnwidth["I"] = 10

}

func SetColumnWidth(f *excelize.File, sheet string, columnwidthmap map[string]int) error {
	for column, width := range columnwidthmap {
		err := f.SetColWidth(sheet, column, column, float64(width))
		if err != nil {
			return err
		}
	}
	return nil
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
	err = SetColumnWidth(f, "Sheet1", columnwidth)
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

	rownumber := 2
	//for _, namespaceinfo := range nsres.ResourceInfoList {
	//	for _, unitinfo := range namespaceinfo.UnitResourceInfoLists {
	//		rownumber, err = WriteContent[T](f, unitinfo.Name, unitinfo.Namespace, unitinfo.PodResourceInfoLists, rownumber)
	//		if err!= nil {
	//			return err

	//		}
	//	}
	//)
	// sort
	for _, namespaceinfo := range nsres.ResourceInfoList {
		// sort the namespaceinfo by the waste of the unit
		podlist := make([]string, 0, len(namespaceinfo.UnitResourceInfoLists))
		for podname := range namespaceinfo.UnitResourceInfoLists {

			podlist = append(podlist, podname)
		}
		sort.SliceStable(podlist, func(i, j int) bool {
			return CalcuateWasteByUnit(namespaceinfo.UnitResourceInfoLists[podlist[i]].PodResourceInfoLists) > CalcuateWasteByUnit(namespaceinfo.UnitResourceInfoLists[podlist[j]].PodResourceInfoLists)
		})
		for _, podname := range podlist {
			unitinfo := namespaceinfo.UnitResourceInfoLists[podname]
			rownumber, err = WriteContent(f, unitinfo.Namespace, unitinfo.Name, unitinfo, rownumber)
			if err != nil {
				return err
			}
		}
	}
	//for _, namespaceinfo := range nsres.ResourceInfoList {
	// sort the namespaceinfo by the waste of the unit

	//		for _, unitinfo := range namespaceinfo.UnitResourceInfoLists {

	//			rownumber, err = WriteContent(f, unitinfo.Namespace, unitinfo.Name, unitinfo, rownumber)
	//			if err != nil {
	//				return err
	//			}
	//		}
	//	}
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
	rownumber := 2
	// rownumber代表所写的行数，需要跟着变化，从第二行开始写
	for _, wastecpuinfounit := range unitres.ResourceInfoList {
		rownumber, err = WriteContent(f, wastecpuinfounit.Namespace, wastecpuinfounit.Name, wastecpuinfounit, rownumber)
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

func WriteContent[T ResourceInfo](file *excelize.File, namespace, subjectname string, unitres UnitResourceInfo[T], rownumber int) (int, error) {

	suggestedresrequestmap := make(map[string]string)
	suggestreslimitmap := make(map[string]string)
	var unitwasted string

	// Create a new map with the correct type
	newPodCpuResourceInfoMap := make(map[string]PodResourceInfo[*ContainerCpuResourceInfo])
	newPodMemResourceInfoMap := make(map[string]PodResourceInfo[*ContainerMemoryResourceInfo])
	for podName, podResInfo := range unitres.PodResourceInfoLists {
		switch any(podResInfo).(type) {
		case PodResourceInfo[*ContainerCpuResourceInfo]:
			suggestedresrequestmap = GetHumanReadableCpuRequest(GetSuggestedResourceRequest(unitres))

			// Create a new ContainerInfoLists map with the correct type
			newContainerInfoLists := make(map[string]*ContainerCpuResourceInfo)
			for containerName, containerInfo := range podResInfo.ContainerInfoLists {
				// Perform the type assertion
				if cpuInfo, ok := any(containerInfo).(*ContainerCpuResourceInfo); ok {
					newContainerInfoLists[containerName] = cpuInfo
				} else {
					return rownumber, fmt.Errorf("unexpected type: %T, expected *ContainerCpuResourceInfo", containerInfo)
				}
			}
			// Create a new PodResourceInfo with the correctly typed ContainerInfoLists
			newPodCpuResourceInfoMap[podName] = PodResourceInfo[*ContainerCpuResourceInfo]{ContainerInfoLists: newContainerInfoLists}

			// Create a new UnitResourceInfo with the correctly typed PodResourceInfoLists
			unitRes := UnitCpuResourceInfo{UnitResourceInfo: UnitResourceInfo[*ContainerCpuResourceInfo]{PodResourceInfoLists: newPodCpuResourceInfoMap, ContainerMaxResourceUsage: unitres.ContainerMaxResourceUsage}}
			unitwasted = fmt.Sprintf("%f", CalcuateWasteByUnit(unitres.PodResourceInfoLists))
			suggestedlimitmapfloat64 := GetSuggestedCpuLimit(unitRes)
			for containername, suggestedcpulimit := range suggestedlimitmapfloat64 {
				suggestreslimitmap[containername] = fmt.Sprintf("%f", suggestedcpulimit)
			}

			//suggestreslimitmap = GetSuggestedCpuLimit(UnitCpuResourceInfo{UnitResourceInfo: unitRes})

		case PodResourceInfo[*ContainerMemoryResourceInfo]:
			unitwasted = ByteCountSI(int64(CalcuateWasteByUnit(unitres.PodResourceInfoLists)))
			suggestedresrequestmap = GetHumanReadableMemoryRequest(GetSuggestedResourceRequest(unitres))
			suggestreslimitmap = suggestedresrequestmap
			// Create a new ContainerInfoLists map with the correct type
			newContainerInfoLists := make(map[string]*ContainerMemoryResourceInfo)
			for containerName, containerInfo := range podResInfo.ContainerInfoLists {
				// Perform the type assertion
				if memInfo, ok := any(containerInfo).(*ContainerMemoryResourceInfo); ok {
					newContainerInfoLists[containerName] = memInfo
				} else {
					return rownumber, fmt.Errorf("unexpected type: %T, expected *ContainerCpuResourceInfo", containerInfo)
				}
			}
			// Create a new PodResourceInfo with the correctly typed ContainerInfoLists
			newPodMemResourceInfoMap[podName] = PodResourceInfo[*ContainerMemoryResourceInfo]{ContainerInfoLists: newContainerInfoLists}

			// No type assertion needed here, as the type is already correct
			//unitRes := UnitResourceInfo[*ContainerMemoryResourceInfo]{PodResourceInfoLists: newPodMemResourceInfoMap}

			//unitwasted = ByteCountSI(int64(CalcuateWasteByUnit(unitres.PodResourceInfoLists)))
			//suggestedresrequestmap = GetHumanReadableMemoryRequest(GetSuggestedResourceRequest(unitRes))

			//log.Debug().Msgf("the unitRes is %+v", unitRes)

			//for containername, suggestedresrequest := range suggestedresrequestmap {
			//	log.Debug().Msgf("in namespace %s in unit with name %s,type %s for container %s the suggested request is %s", unitres.Namespace, unitres.Name, unitres.Type, containername, suggestedresrequest)
			//}

			//suggestreslimitmap = GetSuggestedMemoryLimit(UnitMemoryResourceInfo{UnitResourceInfo: unitRes})

		default:
			return rownumber, fmt.Errorf("unsupported resource type: %T", podResInfo)
		}
		//log.Debug().Msgf("the suggestedresrequestmap is %+v", suggestedresrequestmap)
		//log.Debug().Msgf("the suggestreslimitmap is %+v", suggestreslimitmap)
	}
	// 如果一个pod有多个容器，byunit打印的数量会比实际多，因为每个容器都要打印
	for _, podResInfo := range unitres.PodResourceInfoLists {
		// 基于container，如果基于containerinfolists,在多副本时数据重复
		for containername := range podResInfo.ContainerInfoLists {

			containerreqoriginal := podResInfo.ContainerInfoLists[containername].GetRequest()
			containerreq := containerreqoriginal.String()

			containerlimitoriginal := podResInfo.ContainerInfoLists[containername].GetLimit()
			containerlimit := containerlimitoriginal.String()

			cellvaluelists := []CellValue{
				{
					Cell:  fmt.Sprintf("A%d", rownumber),
					Value: rownumber - 1,
				},
				{
					Cell:  fmt.Sprintf("B%d", rownumber),
					Value: namespace,
				},
				{
					Cell:  fmt.Sprintf("C%d", rownumber),
					Value: subjectname,
				},
				{
					Cell:  fmt.Sprintf("D%d", rownumber),
					Value: containername,
				},
				{
					Cell:  fmt.Sprintf("E%d", rownumber),
					Value: containerreq,
				},
				{
					Cell:  fmt.Sprintf("F%d", rownumber),
					Value: suggestedresrequestmap[containername],
				},
				{
					Cell:  fmt.Sprintf("G%d", rownumber),
					Value: containerlimit,
				},
				{Cell: fmt.Sprintf("H%d", rownumber),
					Value: suggestreslimitmap[containername]},
				{
					Cell: fmt.Sprintf("I%d", rownumber),
					// Convert podcpuinfomap to map[string]PodResourceInfo[*ContainerCpuResourceInfo]
					Value: unitwasted,
				},
			}
			//if _, ok := any(podResInfo).(PodResourceInfo[*ContainerCpuResourceInfo]); ok {
			//	cellvaluelists = append(cellvaluelists, CellValue{Cell: fmt.Sprintf("H%d", rownumber), Value: suggestreslimitmap[containername]})
			//}

			for _, cellvalue := range cellvaluelists {
				err := file.SetCellValue("Sheet1", cellvalue.Cell, cellvalue.Value)
				if err != nil {
					return rownumber, err
				}

			}
			rownumber++

		}
		break
	}
	return rownumber, nil

}
