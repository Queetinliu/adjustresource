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

func PrepareExcel(filename, sheetname string) (*excelize.File, int, error) {
	var f *excelize.File
	var err error
	fullPath := fmt.Sprintf("%s/%s", excelpath, filename)
	if _, err = os.Stat(fullPath); os.IsNotExist(err) {
		f = excelize.NewFile()
	} else {
		f, err = excelize.OpenFile(fullPath)
		if err != nil {
			return nil, 0, err
		}
	}

	var Sheetname string
	if sheetname == "" {
		Sheetname = "Sheet1"
	} else {
		Sheetname = sheetname
	}
	// Create a new sheet.
	index, err := f.NewSheet(Sheetname)
	if err != nil {
		return nil, 0, err
	}
	err = SetColumnWidth(f, Sheetname, columnwidth)
	if err != nil {
		return nil, 0, err
	}
	return f, index, nil
}

func SaveExcel(f *excelize.File, filename string) error {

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

func PrepareExcelHeader[T ResourceInfo](nsres *ResourceByNameSpace[T], f *excelize.File, sheetname string) error {
	var err error
	switch any(nsres.ResourceInfoList).(type) {
	case []NamespaceResourceInfo[*ContainerCpuResourceInfo]:
		err = WriteExcelHeaderForCpu(f, sheetname)
		if err != nil {
			return err
		}
	case []NamespaceResourceInfo[*ContainerMemoryResourceInfo]:
		err = WriteExcelHeaderForMemory(f, sheetname)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("the resource type is not supported")
	}
	return nil
}

func (nsres *ResourceByNameSpace[T]) WriteExcel(excelfilename, sheetname string) error {
	f, _, err := PrepareExcel(excelfilename, sheetname)
	if err != nil {
		return err
	}
	err = PrepareExcelHeader(nsres, f, sheetname)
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
			rownumber, err = WriteContent(f, sheetname, unitinfo.Namespace, unitinfo.Name, unitinfo, rownumber)
			if err != nil {
				return err
			}
		}
	}

	err = SaveExcel(f, excelfilename)
	if err != nil {
		return err
	}
	return nil
}
func (cpunsres *CpuByNameSpace) WriteExcel(excelfilename, sheetname string) error {
	return cpunsres.ResourceByNameSpace.WriteExcel(excelfilename, sheetname)
}
func (memnsres *MemoryByNameSpace) WriteExcel(excelfilename, sheetname string) error {
	return memnsres.ResourceByNameSpace.WriteExcel(excelfilename, sheetname)
}

func (unitres *ResourceByUnit[T]) WriteExcel(filename, sheetname string) error {
	f, _, err := PrepareExcel(filename, sheetname)
	if err != nil {
		return err
	}
	switch any(unitres.ResourceInfoList).(type) {
	case []UnitResourceInfo[*ContainerCpuResourceInfo]:
		err = WriteExcelHeaderForCpu(f, sheetname)
		if err != nil {
			return err
		}
	case []UnitResourceInfo[*ContainerMemoryResourceInfo]:
		err = WriteExcelHeaderForMemory(f, sheetname)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("the resource type is not supported")
	}
	rownumber := 2
	// rownumber代表所写的行数，需要跟着变化，从第二行开始写
	for _, wastecpuinfounit := range unitres.ResourceInfoList {
		rownumber, err = WriteContent(f, sheetname, wastecpuinfounit.Namespace, wastecpuinfounit.Name, wastecpuinfounit, rownumber)
		if err != nil {
			return err
		}
	}
	err = SaveExcel(f, filename)
	if err != nil {
		return err
	}
	return nil
}
func (cpuunit *CpuByUnit) WriteExcel(filename, sheetname string) error {
	return cpuunit.ResourceByUnit.WriteExcel(filename, sheetname)
}
func (memunit *MemoryByUnit) WriteExcel(filename, sheetname string) error {
	return memunit.ResourceByUnit.WriteExcel(filename, sheetname)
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
	bothheaders = []CellValue{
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
		{
			Cell:  "J1",
			Value: "CurrentMemReq",
		},
		{
			Cell:  "K1",
			Value: "SuggestedMemReq",
		},
		{
			Cell:  "L1",
			Value: "CurrentMemLimit",
		},
		{
			Cell:  "M1",
			Value: "SuggestedMemLimit",
		},
		{
			Cell:  "N1",
			Value: "WastedMemory",
		},
	}
)

func WriteExcelHeader(file *excelize.File, headers []CellValue, sheetname string) error {
	var Sheetname string
	if sheetname == "" {
		Sheetname = "Sheet1"
	} else {
		Sheetname = sheetname
	}
	// should we check if sheet exists first?
	// if not, create it
	// if Sheetname != "Sheet1" {
	// 	_, err := file.NewSheet(Sheetname)
	// 	if err != nil {
	// 		return err
	// 	}
	// }

	for _, cellvalue := range headers {
		err := file.SetCellValue(Sheetname, cellvalue.Cell, cellvalue.Value)
		if err != nil {
			return err
		}
	}
	return nil

}

func WriteExcelHeaderForCpu(file *excelize.File, sheetname string) error {
	return WriteExcelHeader(file, cpuheaders, sheetname)
}
func WriteExcelHeaderForMemory(file *excelize.File, sheetname string) error {
	return WriteExcelHeader(file, memoryheaders, sheetname)
}
func WriteExcelHeaderForBoth(file *excelize.File, sheetname string) error {
	return WriteExcelHeader(file, bothheaders, sheetname)
}

func WriteContent[T ResourceInfo](file *excelize.File, sheetname string, namespace, subjectname string, unitres UnitResourceInfo[T], rownumber int) (int, error) {
	var Sheetname string
	if sheetname == "" {
		Sheetname = "Sheet1"
	} else {
		Sheetname = sheetname
	}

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
				err := file.SetCellValue(Sheetname, cellvalue.Cell, cellvalue.Value)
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
