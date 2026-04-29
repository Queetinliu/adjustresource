package pkg

import (
	"fmt"
	"log"
	"os"

	//"sort"
	"strings"

	"github.com/xuri/excelize/v2"
)

const (
	excelpath = "/root/k8scpuadjust"
)

var columnwidth = make(map[string]int)
var sharedHeaders = []map[string]string{
	{"A1": "ID"},
	{"B1": "NameSpace"},
	{"C1": "Name"},
	{"D1": "ContainerName"},
}

var cpuheaderfields = []string{"CurrentCpuReq", "SuggestedCpuReq", "CurrentCpuLimit", "SuggestedCpuLimit", "WastedCpu"}
var memoryheaderfields = []string{"CurrentMemReq", "SuggestedMemReq", "CurrentMemLimit", "SuggestedMemLimit", "WastedMemory"}
var bothheaderfields = []string{"CurrentMemReq", "SuggestedMemReq", "CurrentMemLimit", "SuggestedMemLimit", "WastedMemory", "CurrentCpuReq",
	"SuggestedCpuReq", "CurrentCpuLimit", "SuggestedCpuLimit", "WastedCpu"}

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
	columnwidth["J"] = 14
	columnwidth["K"] = 16
	columnwidth["L"] = 16
	columnwidth["M"] = 18
	columnwidth["N"] = 10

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

// 这里准备excel文件，如果文件不存在就创建，如果存在就打开，并且准备sheet，最后返回文件对象和sheet的index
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

// func (nsres *ResourceByNameSpace[T]) WriteExcel(excelfilename, sheetname string) error {
// 	f, _, err := PrepareExcel(excelfilename, sheetname)
// 	if err != nil {
// 		return err
// 	}
// 	err = PrepareExcelHeader(nsres, f, sheetname)
// 	if err != nil {
// 		return err
// 	}
// 	rownumber := 2

// 	for _, namespaceinfo := range nsres.ResourceInfoList {
// 		// sort the namespaceinfo by the waste of the unit
// 		podlist := make([]string, 0, len(namespaceinfo.UnitResourceInfoLists))
// 		for podname := range namespaceinfo.UnitResourceInfoLists {
// 			podlist = append(podlist, podname)
// 		}
// 		sort.SliceStable(podlist, func(i, j int) bool {
// 			return CalcuateWasteByUnit(namespaceinfo.UnitResourceInfoLists[podlist[i]].PodResourceInfoLists) > CalcuateWasteByUnit(namespaceinfo.UnitResourceInfoLists[podlist[j]].PodResourceInfoLists)
// 		})
// 		for _, podname := range podlist {
// 			unitinfo := namespaceinfo.UnitResourceInfoLists[podname]
// 			rownumber, err = WriteContent(f, sheetname, unitinfo.Namespace, unitinfo.Name, unitinfo, rownumber)
// 			if err != nil {
// 				return err
// 			}
// 		}
// 	}

// 	err = SaveExcel(f, excelfilename)
// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }
// func (cpunsres *CpuByNameSpace) WriteExcel(excelfilename, sheetname string) error {
// 	return cpunsres.ResourceByNameSpace.WriteExcel(excelfilename, sheetname)
// }
// func (memnsres *MemoryByNameSpace) WriteExcel(excelfilename, sheetname string) error {
// 	return memnsres.ResourceByNameSpace.WriteExcel(excelfilename, sheetname)
// }

//	func (unitres *ResourceByUnit[T]) WriteExcel(filename, sheetname string) error {
//		f, _, err := PrepareExcel(filename, sheetname)
//		if err != nil {
//			return err
//		}
//		switch any(unitres.ResourceInfoList).(type) {
//		case []UnitResourceInfo[*ContainerCpuResourceInfo]:
//			err = WriteExcelHeaderForCpu(f, sheetname)
//			if err != nil {
//				return err
//			}
//		case []UnitResourceInfo[*ContainerMemoryResourceInfo]:
//			err = WriteExcelHeaderForMemory(f, sheetname)
//			if err != nil {
//				return err
//			}
//		default:
//			return fmt.Errorf("the resource type is not supported")
//		}
//		rownumber := 2
//		// rownumber代表所写的行数，需要跟着变化，从第二行开始写
//		for _, wastecpuinfounit := range unitres.ResourceInfoList {
//			rownumber, err = WriteContent(f, sheetname, wastecpuinfounit.Namespace, wastecpuinfounit.Name, wastecpuinfounit, rownumber)
//			if err != nil {
//				return err
//			}
//		}
//		err = SaveExcel(f, filename)
//		if err != nil {
//			return err
//		}
//		return nil
//	}
func WriteExcel[T ResourceInfo](filename, sheetname string, unitlists []UnitResourceInfo[T]) error {
	f, _, err := PrepareExcel(filename, sheetname)
	if err != nil {
		return err
	}
	// 这里需要区分是cpu资源还是内存资源，来写不同的表头
	switch any(unitlists[0]).(type) {

	//switch any(ResourceInfo).(type) {
	case UnitResourceInfo[*ContainerCpuResourceInfo]:
		err = WriteExcelHeaderForCpu(f, sheetname)
		if err != nil {
			return err
		}
	case UnitResourceInfo[*ContainerMemoryResourceInfo]:
		err = WriteExcelHeaderForMemory(f, sheetname)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("the resource type is not supported")
	}
	rownumber := 2
	// rownumber代表所写的行数，需要跟着变化，从第二行开始写
	for _, wastecpuinfounit := range unitlists {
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

// func (cpuunit *CpuByUnit) WriteExcel(filename, sheetname string) error {
// 	return cpuunit.ResourceByUnit.WriteExcel(filename, sheetname)
// }
// func (memunit *MemoryByUnit) WriteExcel(filename, sheetname string) error {
// 	return memunit.ResourceByUnit.WriteExcel(filename, sheetname)
// }

type CellValue struct {
	Cell  string
	Value interface{}
}

// var (
//     sharedHeaders = []CellValue{
// 		{Cell: "A1", Value: "ID"},
// 		{Cell: "B1", Value: "NameSpace"},
// 		{Cell: "C1", Value: "Name"},
// 		{Cell: "D1", Value: "ContainerName"},
// 	}

// 	cpuheaders = []CellValue{
// 		{
// 			Cell:  "A1",
// 			Value: "ID",
// 		},
// 		{
// 			Cell:  "B1",
// 			Value: "NameSpace",
// 		},
// 		{
// 			Cell:  "C1",
// 			Value: "Name",
// 		},
// 		{
// 			Cell:  "D1",
// 			Value: "ContainerName",
// 		},
// 		{
// 			Cell:  "E1",
// 			Value: "CurrentCpuReq",
// 		},
// 		{
// 			Cell:  "F1",
// 			Value: "SuggestedCpuReq",
// 		},
// 		{
// 			Cell:  "G1",
// 			Value: "CurrentCpuLimit",
// 		},
// 		{
// 			Cell:  "H1",
// 			Value: "SuggestedCpuLimit",
// 		},
// 		{
// 			Cell:  "I1",
// 			Value: "WastedCpu",
// 		},
// 	}
// 	memoryheaders = []CellValue{
// 		{
// 			Cell:  "A1",
// 			Value: "ID",
// 		},
// 		{
// 			Cell:  "B1",
// 			Value: "NameSpace",
// 		},
// 		{
// 			Cell:  "C1",
// 			Value: "Name",
// 		},
// 		{
// 			Cell:  "D1",
// 			Value: "ContainerName",
// 		},
// 		{
// 			Cell:  "E1",
// 			Value: "CurrentMemReq",
// 		},
// 		{
// 			Cell:  "F1",
// 			Value: "SuggestedMemReq",
// 		},
// 		{
// 			Cell:  "G1",
// 			Value: "CurrentMemLimit",
// 		},
// 		{
// 			Cell:  "H1",
// 			Value: "SuggestedMemLimit",
// 		},
// 		{
// 			Cell:  "I1",
// 			Value: "WastedMemory",
// 		},
// 	}
// 	bothheaders = []CellValue{
// 		{
// 			Cell:  "A1",
// 			Value: "ID",
// 		},
// 		{
// 			Cell:  "B1",
// 			Value: "NameSpace",
// 		},
// 		{
// 			Cell:  "C1",
// 			Value: "Name",
// 		},
// 		{
// 			Cell:  "D1",
// 			Value: "ContainerName",
// 		},
// 		{
// 			Cell:  "E1",
// 			Value: "CurrentCpuReq",
// 		},
// 		{
// 			Cell:  "F1",
// 			Value: "SuggestedCpuReq",
// 		},
// 		{
// 			Cell:  "G1",
// 			Value: "CurrentCpuLimit",
// 		},
// 		{
// 			Cell:  "H1",
// 			Value: "SuggestedCpuLimit",
// 		},
// 		{
// 			Cell:  "I1",
// 			Value: "WastedCpu",
// 		},
// 		{
// 			Cell:  "J1",
// 			Value: "CurrentMemReq",
// 		},
// 		{
// 			Cell:  "K1",
// 			Value: "SuggestedMemReq",
// 		},
// 		{
// 			Cell:  "L1",
// 			Value: "CurrentMemLimit",
// 		},
// 		{
// 			Cell:  "M1",
// 			Value: "SuggestedMemLimit",
// 		},
// 		{
// 			Cell:  "N1",
// 			Value: "WastedMemory",
// 		},
// 	}
// )

func generateheaders(prefix []map[string]string, fields []string) []map[string]string {
	var lastheader string
	for key := range prefix[len(prefix)-1] {
		lastheader = key
	}
	lastcolumn := []rune(strings.Replace(lastheader, "1", "", 1))
	//headers := make([]map[string]string, len(prefix)+len(fields))
	newheaders := make([]map[string]string, len(fields))
	for i, field := range fields {
		lastcolumnstr := string(lastcolumn[0]+rune(i+1)) + "1"
		newheaders[i] = map[string]string{
			lastcolumnstr: field,
		}
	}
	headers := append(prefix, newheaders...)
	return headers

}

func WriteExcelHeader(file *excelize.File, headers []map[string]string, sheetname string) error {
	var Sheetname string
	if sheetname == "" {
		Sheetname = "Sheet1"
	} else {
		Sheetname = sheetname
	}
	for _, header := range headers {
		for cell, value := range header {

			err := file.SetCellValue(Sheetname, cell, value)
			if err != nil {
				return err
			}
		}
	}
	return nil

}

func WriteExcelHeaderForCpu(file *excelize.File, sheetname string) error {
	cpuheaders := generateheaders(sharedHeaders, cpuheaderfields)
	return WriteExcelHeader(file, cpuheaders, sheetname)
}
func WriteExcelHeaderForMemory(file *excelize.File, sheetname string) error {
	memoryheaders := generateheaders(sharedHeaders, memoryheaderfields)
	return WriteExcelHeader(file, memoryheaders, sheetname)
}

//	func WriteExcelHeaderForBoth(file *excelize.File, sheetname string) error {
//		// memoryheaders := generateheaders(sharedHeaders, memoryheaderfields)
//		// log.Printf("memoryheaders: %#v", memoryheaders)
//		bothheaders := generateheaders(sharedHeaders, bothheaderfields)
//		//log.Printf("bothheaders: %#v", bothheaders)
//		return WriteExcelHeader(file, bothheaders, sheetname)
//	}
func WriteExcelHeaderCpuMemory(file *excelize.File, sheetname string) error {
	// memoryheaders := generateheaders(sharedHeaders, memoryheaderfields)
	// log.Printf("memoryheaders: %#v", memoryheaders)

	cpuheaders := generateheaders(sharedHeaders, cpuheaderfields)
	cpumemoryheaders := generateheaders(cpuheaders, memoryheaderfields)
	//log.Printf("bothheaders: %#v", bothheaders)
	return WriteExcelHeader(file, cpumemoryheaders, sheetname)
}
func WriteExcelHeaderMemoryCpu(file *excelize.File, sheetname string) error {
	memoryheaders := generateheaders(sharedHeaders, memoryheaderfields)
	// log.Printf("memoryheaders: %#v", memoryheaders)
	memorycpuheaders := generateheaders(memoryheaders, cpuheaderfields)
	//log.Printf("bothheaders: %#v", bothheaders)
	return WriteExcelHeader(file, memorycpuheaders, sheetname)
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
	for _, podResInfo := range unitres.PodResourceInfoLists {
		switch any(podResInfo).(type) {
		case PodResourceInfo[*ContainerCpuResourceInfo]:
			_, ok := any(podResInfo).(PodResourceInfo[*ContainerCpuResourceInfo])
			if !ok {
				return rownumber, fmt.Errorf("unexpected type for pod resource info: %T, expected PodResourceInfo[*ContainerCpuResourceInfo]", podResInfo)
			}
			var err error
			suggestedresrequestmap, suggestreslimitmap, unitwasted, err = GenerateCpuWastedAndSuggestedValues(unitres)
			if err != nil {
				return rownumber, err
			}

		case PodResourceInfo[*ContainerMemoryResourceInfo]:
			_, ok := any(podResInfo).(PodResourceInfo[*ContainerMemoryResourceInfo])
			if !ok {
				return rownumber, fmt.Errorf("unexpected type for pod resource info: %T, expected PodResourceInfo[*ContainerMemoryResourceInfo]", podResInfo)
			}
			var err error
			suggestedresrequestmap, suggestreslimitmap, unitwasted, err = GenerateMemoryWastedAndSuggestedValues(unitres)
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

// combine the memory unit resource lists and cpu unit resource lists into [][]map[string]string for writing into excel
func CombineCpuAndMemoryUnitResourceInfo(memoryunitreslist []UnitResourceInfo[*ContainerMemoryResourceInfo], cpuunitreslist []UnitResourceInfo[*ContainerCpuResourceInfo]) ([]map[string]string, string, error) {
	//bothheaders := generateheaders(sharedHeaders, bothheaderfields)
	memunitnumbers := len(memoryunitreslist)
	cpuunitnumbers := len(cpuunitreslist)
	//var combined []map[string]string
	combinedlists := make([]map[string]string, 0)

	type MatchedResourceInfo struct {
		Namespace     string
		UnitName      string
		ContainerName string
	}

	matchedreslists := make([]MatchedResourceInfo, 0)

	if memunitnumbers >= cpuunitnumbers {
		//combined = make([]map[string]string, memunitnumbers)
		
		i := 0
		for _, memunit := range memoryunitreslist {
			if memunit.PodResourceInfoLists == nil {
				continue
			}
			for _, podmemoryresinfo := range memunit.PodResourceInfoLists {

				var memoryreq, memorylimit string
				for memcontainername, containermemresinfo := range podmemoryresinfo.ContainerInfoLists {
					if containermemresinfo == nil {
						continue
					}
					memoryreqoriginal := containermemresinfo.GetRequest()
					memoryreq = memoryreqoriginal.String()

					memorylimitoriginal := containermemresinfo.GetLimit()
					memorylimit = memorylimitoriginal.String()

					suggestedmemoryrequestmap, suggestedmemorylimitmap, memorywasted, err := GenerateMemoryWastedAndSuggestedValues(memunit)
					if err != nil {
						return nil, "", err
					}
					// 这里需要找到对应的cpu资源信息，基于pod和container进行匹配
					var cpuContainerInfo *ContainerCpuResourceInfo
					//var cpuPodResInfo PodResourceInfo[*ContainerCpuResourceInfo]
					var cpuUnit UnitResourceInfo[*ContainerCpuResourceInfo]

					var cpureq, cpucpulimit, cpuwasted string
					var suggestedcpurequestmap, suggestedcpulimitmap map[string]string
					for _, cpuunit := range cpuunitreslist {
						if cpuunit.Namespace == memunit.Namespace && cpuunit.Name == memunit.Name {
							for _, podcpuresinfo := range cpuunit.PodResourceInfoLists {
								for cpucontainername, containercpuresinfo := range podcpuresinfo.ContainerInfoLists {
									if cpucontainername == memcontainername {
										cpuContainerInfo = containercpuresinfo

										// and we delete the matched cpu resource info from the cpu unit resource list.we'll write the unmatched cpu resource info into excel after the loop of memory unit resource list

									}
								}
								break

								// cpuPodResInfo, ok := any(cpuunit.PodResourceInfoLists[podname]).(PodResourceInfo[*ContainerCpuResourceInfo])
								// if !ok {
								// 	return nil, "", fmt.Errorf("unexpected type for pod resource info: %T, expected PodResourceInfo[*ContainerCpuResourceInfo]", cpuunit.PodResourceInfoLists[podname])
								// }
								// cpuContainerInfo = cpuPodResInfo.ContainerInfoLists[containername]
								// cpuUnit = cpuunit

							}
							//break
						}

					}

					if cpuContainerInfo == nil {
						// setting the cpu related fields to empty string if no matching cpu resource info is found, and log the error
						log.Printf("no matching CPU resource info found for workload %s in namespace %s, setting CPU related fields to empty string", cpuUnit.Name, cpuUnit.Namespace)
						combined := map[string]string{
							fmt.Sprintf("A%d", i+2): fmt.Sprintf("%d", i+1),
							fmt.Sprintf("B%d", i+2): memunit.Namespace,
							fmt.Sprintf("C%d", i+2): memunit.Name,
							fmt.Sprintf("D%d", i+2): memcontainername,
							fmt.Sprintf("E%d", i+2): memoryreq,
							fmt.Sprintf("F%d", i+2): suggestedmemoryrequestmap[memcontainername],
							fmt.Sprintf("G%d", i+2): memorylimit,
							fmt.Sprintf("H%d", i+2): suggestedmemorylimitmap[memcontainername],
							fmt.Sprintf("I%d", i+2): fmt.Sprintf("%s", memorywasted),
							fmt.Sprintf("J%d", i+2): "",
							fmt.Sprintf("K%d", i+2): "",
							fmt.Sprintf("L%d", i+2): "",
							fmt.Sprintf("M%d", i+2): "",
							fmt.Sprintf("N%d", i+2): "",
						}
						//
						combinedlists = append(combinedlists, combined)
						//
						// combinedlists = append(combinedlists, map[string]string{
						// 	fmt.Sprintf("A%d", i+2): fmt.Sprintf("%d", i+1),
						// 	fmt.Sprintf("B%d", i+2): memunit.Namespace,
						// 	fmt.Sprintf("C%d", i+2): memunit.Name,
						// 	fmt.Sprintf("D%d", i+2): containername,
						// 	fmt.Sprintf("E%d", i+2): memoryreq,
						// 	fmt.Sprintf("F%d", i+2): suggestedmemoryrequestmap[containername],
						// 	fmt.Sprintf("G%d", i+2): memorylimit,
						// 	fmt.Sprintf("H%d", i+2): suggestedmemorylimitmap[containername],
						// 	fmt.Sprintf("I%d", i+2): fmt.Sprintf("%s", memorywasted),
						// 	fmt.Sprintf("J%d", i+2): "",
						// 	fmt.Sprintf("K%d", i+2): "",
						// 	fmt.Sprintf("L%d", i+2): "",
						// 	fmt.Sprintf("M%d", i+2): "",
						// 	fmt.Sprintf("N%d", i+2): "",
						// })
						i++
						//log.Printf("combined: %#v,i: %d,containername: %s", combined, i, containername)
					} else {
						cpureqoriginal := cpuContainerInfo.GetRequest()
						cpureq = cpureqoriginal.String()

						cpucpulimitoriginal := cpuContainerInfo.GetLimit()
						cpucpulimit = cpucpulimitoriginal.String()
						//log.Printf("cpuUnit: %#v, cpuPodResInfo: %#v, cpuContainerInfo: %#v,podname: %s", cpuUnit, cpuPodResInfo, cpuContainerInfo, podname)
						suggestedcpurequestmap, suggestedcpulimitmap, cpuwasted, err = GenerateCpuWastedAndSuggestedValues(cpuUnit)
						if err != nil {
							return nil, "", err
						}
						combined := map[string]string{
							fmt.Sprintf("A%d", i+2): fmt.Sprintf("%d", i+1),
							fmt.Sprintf("B%d", i+2): memunit.Namespace,
							fmt.Sprintf("C%d", i+2): memunit.Name,
							fmt.Sprintf("D%d", i+2): memcontainername,
							fmt.Sprintf("E%d", i+2): memoryreq,
							fmt.Sprintf("F%d", i+2): suggestedmemoryrequestmap[memcontainername],
							fmt.Sprintf("G%d", i+2): memorylimit,
							fmt.Sprintf("H%d", i+2): suggestedmemorylimitmap[memcontainername],
							fmt.Sprintf("I%d", i+2): fmt.Sprintf("%s", memorywasted),
							fmt.Sprintf("J%d", i+2): cpureq,
							fmt.Sprintf("K%d", i+2): suggestedcpurequestmap[memcontainername],
							fmt.Sprintf("L%d", i+2): cpucpulimit,
							fmt.Sprintf("M%d", i+2): suggestedcpulimitmap[memcontainername],
							fmt.Sprintf("N%d", i+2): fmt.Sprintf("%s", cpuwasted),
						}
						combinedlists = append(combinedlists, combined)
						// combinedlists = append(combinedlists, map[string]string{
						// 	fmt.Sprintf("A%d", i+2): fmt.Sprintf("%d", i+1),
						// 	fmt.Sprintf("B%d", i+2): memunit.Namespace,
						// 	fmt.Sprintf("C%d", i+2): memunit.Name,
						// 	fmt.Sprintf("D%d", i+2): containername,
						// 	fmt.Sprintf("E%d", i+2): memoryreq,
						// 	fmt.Sprintf("F%d", i+2): suggestedmemoryrequestmap[containername],
						// 	fmt.Sprintf("G%d", i+2): memorylimit,
						// 	fmt.Sprintf("H%d", i+2): suggestedmemorylimitmap[containername],
						// 	fmt.Sprintf("I%d", i+2): fmt.Sprintf("%s", memorywasted),
						// 	fmt.Sprintf("J%d", i+2): cpureq,
						// 	fmt.Sprintf("K%d", i+2): suggestedcpurequestmap[containername],
						// 	fmt.Sprintf("L%d", i+2): cpucpulimit,
						// 	fmt.Sprintf("M%d", i+2): suggestedcpulimitmap[containername],
						// 	fmt.Sprintf("N%d", i+2): fmt.Sprintf("%s", cpuwasted),
						// })
						i++
						matchedreslists = append(matchedreslists, MatchedResourceInfo{
							Namespace:     memunit.Namespace,
							UnitName:      memunit.Name,
							ContainerName: memcontainername,
						})
						//log.Printf("combined: %#v,i: %d,containername: %s", combined, i, containername)
					}
				}
				break
			}
			//log.Printf("suggestedcpurequestmap: %#v, suggestedcpulimitmap: %#v, cpuwasted: %s", suggestedcpurequestmap, suggestedcpulimitmap, cpuwasted)
			// 这里的i+2是因为表头占了一行，数据从第二行开始写

		}
		for _, cpuunit := range cpuunitreslist {
			if cpuunit.PodResourceInfoLists == nil {
				continue
			}
			for _, podcpuresinfo := range cpuunit.PodResourceInfoLists {
				for cpucontainername, containercpuresinfo := range podcpuresinfo.ContainerInfoLists {
					if containercpuresinfo == nil {
						continue
					}
					// check if the cpu resource info is matched with any memory resource info, if not, write it into excel with empty string for memory related fields
					isMatched := false
					for _, matchedres := range matchedreslists {
						if matchedres.Namespace == cpuunit.Namespace && matchedres.UnitName == cpuunit.Name && matchedres.ContainerName == cpucontainername {
							isMatched = true
							break
						}
					}
					if !isMatched {
						cpureqoriginal := containercpuresinfo.GetRequest()
						cpureq := cpureqoriginal.String()

						cpucpulimitoriginal := containercpuresinfo.GetLimit()
						cpucpulimit := cpucpulimitoriginal.String()
						suggestedcpurequestmap, suggestedcpulimitmap, cpuwasted, err := GenerateCpuWastedAndSuggestedValues(cpuunit)
						if err != nil {
							return nil, "", err
						}
						combined := map[string]string{
							fmt.Sprintf("A%d", i+2): fmt.Sprintf("%d", i+1),
							fmt.Sprintf("B%d", i+2): cpuunit.Namespace,
							fmt.Sprintf("C%d", i+2): cpuunit.Name,
							fmt.Sprintf("D%d", i+2): cpucontainername,
							fmt.Sprintf("E%d", i+2): "",
							fmt.Sprintf("F%d", i+2): "",
							fmt.Sprintf("G%d", i+2): "",
							fmt.Sprintf("H%d", i+2): "",
							fmt.Sprintf("I%d", i+2): "",
							fmt.Sprintf("J%d", i+2): cpureq,
							fmt.Sprintf("K%d", i+2): suggestedcpurequestmap[cpucontainername],
							fmt.Sprintf("L%d", i+2): cpucpulimit,
							fmt.Sprintf("M%d", i+2): suggestedcpulimitmap[cpucontainername],
							fmt.Sprintf("N%d", i+2): fmt.Sprintf("%s", cpuwasted),
						}
						combinedlists = append(combinedlists, combined)
						i++
					}
				}
				break
			}
		}

		return combinedlists, "memorycpu", nil
	} else {
		combinedlists := make([]map[string]string, 0)
		
		i := 0
		for _, cpuunit := range cpuunitreslist {
			if cpuunit.PodResourceInfoLists == nil {
				continue
			}
			for podname, podcpuresinfo := range cpuunit.PodResourceInfoLists {
				var cpureq, cpucpulimit string

				for cpucontainername, containercpuresinfo := range podcpuresinfo.ContainerInfoLists {
					if containercpuresinfo == nil {
						continue
					}
					cpureqoriginal := containercpuresinfo.GetRequest()
					cpureq = cpureqoriginal.String()

					cpucpulimitoriginal := containercpuresinfo.GetLimit()
					cpucpulimit = cpucpulimitoriginal.String()
					suggestedcpurequestmap, suggestedcpulimitmap, cpuwasted, err := GenerateCpuWastedAndSuggestedValues(cpuunit)
					if err != nil {
						return nil, "", err
					}

					// 这里需要找到对应的内存资源信息，基于pod和container进行匹配
					var memoryContainerInfo *ContainerMemoryResourceInfo
					var memoryUnit UnitResourceInfo[*ContainerMemoryResourceInfo]

					for _, memunit := range memoryunitreslist {
						if memunit.Namespace == cpuunit.Namespace && memunit.Name == cpuunit.Name {
							for _, podmemresinfo := range memunit.PodResourceInfoLists {
								for memcontainername, containermemresinfo := range podmemresinfo.ContainerInfoLists {
									if memcontainername == cpucontainername {
										memoryContainerInfo = containermemresinfo
									}
								}
								break

							}

							//break
						}

					}
					var memoryreq, memorylimit, memorywasted string
					var suggestedmemoryrequestmap, suggestedmemorylimitmap map[string]string
					if memoryContainerInfo == nil {
						// setting the memory related fields to empty string if no matching memory resource info is found, and log the error
						log.Printf("no matching Memory resource info found for pod %s and container %s, setting Memory related fields to empty string", podname, cpucontainername)

						//return nil, fmt.Errorf("no matching Memory resource info found for pod %s and container %s", podname, containername)
						combinedlists = append(combinedlists, map[string]string{
							fmt.Sprintf("A%d", i+2): fmt.Sprintf("%d", i+1),
							fmt.Sprintf("B%d", i+2): cpuunit.Namespace,
							fmt.Sprintf("C%d", i+2): cpuunit.Name,
							fmt.Sprintf("D%d", i+2): cpucontainername,
							fmt.Sprintf("E%d", i+2): "",
							fmt.Sprintf("F%d", i+2): "",
							fmt.Sprintf("G%d", i+2): "",
							fmt.Sprintf("H%d", i+2): "",
							fmt.Sprintf("I%d", i+2): "",
							fmt.Sprintf("J%d", i+2): cpureq,
							fmt.Sprintf("K%d", i+2): suggestedcpurequestmap[cpucontainername],
							fmt.Sprintf("L%d", i+2): cpucpulimit,
							fmt.Sprintf("M%d", i+2): suggestedcpulimitmap[cpucontainername],
							fmt.Sprintf("N%d", i+2): fmt.Sprintf("%s", cpuwasted),
						})
						i++
					} else {
						memoryreqoriginal := memoryContainerInfo.GetRequest()
						memoryreq = memoryreqoriginal.String()

						memorylimitoriginal := memoryContainerInfo.GetLimit()
						memorylimit = memorylimitoriginal.String()
						suggestedmemoryrequestmap, suggestedmemorylimitmap, memorywasted, err = GenerateMemoryWastedAndSuggestedValues(memoryUnit)
						if err != nil {
							return nil, "", err
						}
						combinedlists = append(combinedlists, map[string]string{
							fmt.Sprintf("A%d", i+2): fmt.Sprintf("%d", i+1),
							fmt.Sprintf("B%d", i+2): cpuunit.Namespace,
							fmt.Sprintf("C%d", i+2): cpuunit.Name,
							fmt.Sprintf("D%d", i+2): cpucontainername,
							fmt.Sprintf("E%d", i+2): memoryreq,
							fmt.Sprintf("F%d", i+2): suggestedmemoryrequestmap[cpucontainername],
							fmt.Sprintf("G%d", i+2): memorylimit,
							fmt.Sprintf("H%d", i+2): suggestedmemorylimitmap[cpucontainername],
							fmt.Sprintf("I%d", i+2): fmt.Sprintf("%s", memorywasted),
							fmt.Sprintf("J%d", i+2): cpureq,
							fmt.Sprintf("K%d", i+2): suggestedcpurequestmap[cpucontainername],
							fmt.Sprintf("L%d", i+2): cpucpulimit,
							fmt.Sprintf("M%d", i+2): suggestedcpulimitmap[cpucontainername],
							fmt.Sprintf("N%d", i+2): fmt.Sprintf("%s", cpuwasted),
						})
						i++
						matchedreslists = append(matchedreslists, MatchedResourceInfo{
							Namespace:     cpuunit.Namespace,
							UnitName:      cpuunit.Name,
							ContainerName: cpucontainername,
						})
						//log.Printf("combined: %#v,i: %d,containername: %s", combined, i, containername)
					}

				}
				break
			}

		}
		for _, memunit := range memoryunitreslist {
			if memunit.PodResourceInfoLists == nil {
				continue
			}
			for _, podmemresinfo := range memunit.PodResourceInfoLists {
				var memoryreq, memorylimit string

				for memcontainername, containermemresinfo := range podmemresinfo.ContainerInfoLists {
					if containermemresinfo == nil {
						continue
					}
					// check if the memory resource info is matched with any cpu resource info, if not, write it into excel with empty string for cpu related fields
					isMatched := false
					for _, matchedres := range matchedreslists {
						if matchedres.Namespace == memunit.Namespace && matchedres.UnitName == memunit.Name && matchedres.ContainerName == memcontainername {
							isMatched = true
							break
						}
					}
					if !isMatched {
						memoryreqoriginal := containermemresinfo.GetRequest()
						memoryreq = memoryreqoriginal.String()

						memorylimitoriginal := containermemresinfo.GetLimit()
						memorylimit = memorylimitoriginal.String()
						suggestedmemoryrequestmap, suggestedmemorylimitmap, memorywasted, err := GenerateMemoryWastedAndSuggestedValues(memunit)
						if err != nil {
							return nil, "", err
						}
						combinedlists = append(combinedlists, map[string]string{
							fmt.Sprintf("A%d", i+2): fmt.Sprintf("%d", i+1),
							fmt.Sprintf("B%d", i+2): memunit.Namespace,
							fmt.Sprintf("C%d", i+2): memunit.Name,
							fmt.Sprintf("D%d", i+2): memcontainername,
							fmt.Sprintf("E%d", i+2): "",
							fmt.Sprintf("F%d", i+2): "",
							fmt.Sprintf("G%d", i+2): "",
							fmt.Sprintf("H%d", i+2): "",
							fmt.Sprintf("I%d", i+2): "",
							fmt.Sprintf("J%d", i+2): memoryreq,
							fmt.Sprintf("K%d", i+2): suggestedmemoryrequestmap[memcontainername],
							fmt.Sprintf("L%d", i+2): memorylimit,
							fmt.Sprintf("M%d", i+2): suggestedmemorylimitmap[memcontainername],
							fmt.Sprintf("N%d", i+2): fmt.Sprintf("%s", memorywasted),
						})
						i++
					}
				}
				break
			}
		}

	}

	return combinedlists, "cpumemory", nil
}

func WriteCombinedCpuAndMemoryInfoToExcel(filename string, sheetname string, combined []map[string]string, contenttype string) error {
	var targetSheetname string
	if sheetname == "" {
		targetSheetname = "Sheet1"
	} else {
		targetSheetname = sheetname
	}

	file, _, err := PrepareExcel(filename, targetSheetname)
	if err != nil {
		return err
	}
	switch contenttype {
	case "memorycpu":
		err = WriteExcelHeaderMemoryCpu(file, targetSheetname)
		if err != nil {
			return err
		}
	case "cpumemory":
		err = WriteExcelHeaderCpuMemory(file, targetSheetname)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported content type: %s", contenttype)
	}

	// Since PrepareExcel now creates the sheet, we can just use the name.
	// If the file was new, the default "Sheet1" is created by NewFile(), and our call to NewSheet() might create "Sheet2".
	// We should write to the sheet we intended to create.
	// err = WriteExcelHeaderForBoth(file, targetSheetname)
	// if err != nil {
	// 	return err
	// }
	//log.Printf("combined: %#v,length: %d", combined, len(combined))

	for _, cellvalue := range combined {
		for cell, value := range cellvalue {
			err := file.SetCellValue(targetSheetname, cell, value)
			if err != nil {
				return err
			}
		}
	}
	err = SaveExcel(file, filename)
	if err != nil {
		return err
	}
	return nil
}
