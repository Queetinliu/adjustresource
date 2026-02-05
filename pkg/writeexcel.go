package pkg

import (
	"fmt"
	"os"
	"sort"

	"github.com/xuri/excelize/v2"
)

const (
	excelpath = "/root/k8scpuadjust"
)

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

// 因为计算浪费是将每个容器的请求值与使用值求差值，因此在计算内存浪费时，会出现内存浪费值与 (内存请求值-内存建议值)*pod
// 大很多的情况，因为内存建议值是基于内存使用最大值计算的，而多个副本副本内存使用相差较大就会出现这种情况
// 这是符合预期的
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

func PrepareExcelHeader[T ResourceInfo](nsres *ResourceByNameSpace[T], f *excelize.File) error {
	var err error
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
	return nil
}

func (nsres *ResourceByNameSpace[T]) WriteExcel() error {
	f, index, err := PrepareExcel()
	if err != nil {
		return err
	}
	err = PrepareExcelHeader(nsres, f)
	if err != nil {
		return err
	}
	rownumber := 2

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
	for podName, podResInfo := range unitres.PodResourceInfoLists {
		switch any(podResInfo).(type) {
		case PodResourceInfo[*ContainerCpuResourceInfo]:
			cpuPodResInfo, ok := any(podResInfo).(PodResourceInfo[*ContainerCpuResourceInfo])
			if !ok {
				return rownumber, fmt.Errorf("unexpected type for pod resource info: %T, expected PodResourceInfo[*ContainerCpuResourceInfo]", podResInfo)
			}
			var err error
			suggestedresrequestmap, suggestreslimitmap, unitwasted, err = GenerateCpuWastedAndSuggestedValues(unitres, cpuPodResInfo, podName)
			if err != nil {
				return rownumber, err
			}

		case PodResourceInfo[*ContainerMemoryResourceInfo]:
			MemoryPodResInfo, ok := any(podResInfo).(PodResourceInfo[*ContainerMemoryResourceInfo])
			if !ok {
				return rownumber, fmt.Errorf("unexpected type for pod resource info: %T, expected PodResourceInfo[*ContainerMemoryResourceInfo]", podResInfo)
			}
			var err error
			suggestedresrequestmap, suggestreslimitmap, unitwasted, err = GenerateMemoryWastedAndSuggestedValues(unitres, MemoryPodResInfo, podName)
			if err != nil {
				return rownumber, err
			}
		default:
			return rownumber, fmt.Errorf("unsupported resource type: %T", podResInfo)
		}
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
					Cell:  fmt.Sprintf("I%d", rownumber),
					Value: unitwasted,
				},
			}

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

func GenerateCpuWastedAndSuggestedValues[T ResourceInfo](unitres UnitResourceInfo[T], podResInfo PodResourceInfo[*ContainerCpuResourceInfo], podname string) (map[string]string, map[string]string, string, error) {
	suggestedresrequestmap := GetHumanReadableCpuRequest(GetSuggestedResourceRequest(unitres))
	suggestreslimitmap := make(map[string]string)
	newPodCpuResourceInfoMap := make(map[string]PodResourceInfo[*ContainerCpuResourceInfo])
	var unitwasted string

	// Create a new ContainerInfoLists map with the correct type
	newContainerInfoLists := make(map[string]*ContainerCpuResourceInfo)
	for containerName, containerInfo := range podResInfo.ContainerInfoLists {
		// Perform the type assertion
		if cpuInfo, ok := any(containerInfo).(*ContainerCpuResourceInfo); ok {
			newContainerInfoLists[containerName] = cpuInfo
		} else {
			return suggestedresrequestmap, nil, "", fmt.Errorf("unexpected type: %T, expected *ContainerCpuResourceInfo", containerInfo)
		}
	}
	// Create a new PodResourceInfo with the correctly typed ContainerInfoLists
	newPodCpuResourceInfoMap[podname] = PodResourceInfo[*ContainerCpuResourceInfo]{ContainerInfoLists: newContainerInfoLists}

	// Create a new UnitResourceInfo with the correctly typed PodResourceInfoLists
	unitRes := UnitCpuResourceInfo{UnitResourceInfo: UnitResourceInfo[*ContainerCpuResourceInfo]{PodResourceInfoLists: newPodCpuResourceInfoMap, ContainerMaxResourceUsage: unitres.ContainerMaxResourceUsage}}
	unitwasted = fmt.Sprintf("%f", CalcuateWasteByUnit(unitres.PodResourceInfoLists))
	suggestedlimitmapfloat64 := GetSuggestedCpuLimit(unitRes)
	for containername, suggestedcpulimit := range suggestedlimitmapfloat64 {
		suggestreslimitmap[containername] = fmt.Sprintf("%d", suggestedcpulimit)
	}

	return suggestedresrequestmap, suggestreslimitmap, unitwasted, nil

}

func GenerateMemoryWastedAndSuggestedValues[T ResourceInfo](unitres UnitResourceInfo[T], podResInfo PodResourceInfo[*ContainerMemoryResourceInfo], podname string) (map[string]string, map[string]string, string, error) {
	//suggestedresrequestmap := GetHumanReadableMemoryRequest(GetSuggestedResourceRequest(unitres))

	unitwasted := ByteCountIEC(int64(CalcuateWasteByUnit(unitres.PodResourceInfoLists)))
	suggestedresrequestmap := GetHumanReadableMemoryRequest(GetSuggestedResourceRequest(unitres))

	suggestreslimitmap := suggestedresrequestmap
	// Create a new ContainerInfoLists map with the correct type
	newContainerInfoLists := make(map[string]*ContainerMemoryResourceInfo)
	for containerName, containerInfo := range podResInfo.ContainerInfoLists {
		// Perform the type assertion
		if memInfo, ok := any(containerInfo).(*ContainerMemoryResourceInfo); ok {
			newContainerInfoLists[containerName] = memInfo
		} else {
			return suggestedresrequestmap, nil, "", fmt.Errorf("unexpected type: %T, expected *ContainerMemoryResourceInfo", containerInfo)
		}
	}
	return suggestedresrequestmap, suggestreslimitmap, unitwasted, nil
}
