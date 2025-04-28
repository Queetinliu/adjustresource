package pkg

import (
	"fmt"
	"os"

	"github.com/xuri/excelize/v2"
)

const (
	excelpath = "/root/k8scpuadjust"
)

type CpuByNameSpace struct {
	Filename    string
	CpuInfoList []NamespaceCpuInfo
}

type CpuByUnit struct {
	Filename    string
	CpuInfoList []WasteCpuInfoUnit
}

type WriteExceler interface {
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
		for _, deploymentcpuinfo := range namespacecpuinfo.DeploymentCpuInfoLists {
			count, err = WriteContent(f, namespacecpuinfo.NamespaceName, deploymentcpuinfo.DeploymentName, deploymentcpuinfo.podCpuInfoLists, count)
			if err != nil {
				return err
			}
		}
		for _, statefulsetcpuinfo := range namespacecpuinfo.StateFulSetCpuInfoLists {
			count, err = WriteContent(f, namespacecpuinfo.NamespaceName, statefulsetcpuinfo.StateFulSetName, statefulsetcpuinfo.PodCpuInfoLists, count)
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
	for _, wastecpuinfounit := range cpuunit.CpuInfoList {
		count, err = WriteContent(f, wastecpuinfounit.NamespaceName, wastecpuinfounit.SubjectName, wastecpuinfounit.PodCpuInfoLists, count)
		if err != nil {
			return err
		}
	}
	err = SaveExcel(f, index,cpuunit.Filename)
	if err != nil {
		return err
	}
	return nil
}

/*
func CreateExcelByNameSpace(namespacecpuinfolists []NamespaceCpuInfo) error {
	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Println(err)
		}
	}()
	// Create a new sheet.
	index, err := f.NewSheet("Sheet1")
	if err != nil {
		return err
	}
	err = WriteHeader(f)
	if err != nil {
		return err
	}

	count := 2
	for _, namespacecpuinfo := range namespacecpuinfolists {
		for _, deploymentcpuinfo := range namespacecpuinfo.DeploymentCpuInfoLists {
			count, err = WriteContent(f, namespacecpuinfo.NamespaceName, deploymentcpuinfo.DeploymentName, deploymentcpuinfo.podCpuInfoLists, count)
			if err != nil {
				return err
			}
		}
		for _, statefulsetcpuinfo := range namespacecpuinfo.StateFulSetCpuInfoLists {
			count, err = WriteContent(f, namespacecpuinfo.NamespaceName, statefulsetcpuinfo.StateFulSetName, statefulsetcpuinfo.PodCpuInfoLists, count)
			if err != nil {
				return err
			}
		}
	}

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
	// get time with format YYYYMMDDHHMMSS
	currcenttime := time.Now().Format("20060102150405")
	// save the excel file
	err = f.SaveAs(fmt.Sprintf("%s/%s-bynamespace.xlsx", excelpath, currcenttime))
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

/*
	func WriteExcelByUnit(wastecpuinfounitlists []WasteCpuInfoUnit) error {
		f := excelize.NewFile()
		defer func() {
			if err := f.Close(); err != nil {
				fmt.Println(err)
			}
		}()
		// Create a new sheet.
		index, err := f.NewSheet("Sheet1")
		if err != nil {
			return err
		}
		err = WriteHeader(f)
		if err != nil {
			return err
		}

		count := 2
		for _, wastecpuinfounit := range wastecpuinfounitlists {
			count, err = WriteContent(f, wastecpuinfounit.NamespaceName, wastecpuinfounit.SubjectName, wastecpuinfounit.PodCpuInfoLists, count)
			if err != nil {
				return err
			}
		}
		f.SetActiveSheet(index)

		// check if the  excel path is exist
		// if not, create it
		if _, err := os.Stat(excelpath); os.IsNotExist(err) {
			err = os.Mkdir(excelpath, 0755)
			if err != nil {
				return err
			}
		}
		// get time with format YYYYMMDDHHMMSS
		currcenttime := time.Now().Format("20060102150405")
		// save the excel file
		err = f.SaveAs(fmt.Sprintf("%s/%s-byunit.xlsx", excelpath, currcenttime))
		if err != nil {
			return err
		}
		return nil
	}
*/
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
			Value: "CurrentMemoryReq",
		},
		{
			Cell:  "F1",
			Value: "SuggestedMemoryReq",
		},
		{
			Cell:  "G1",
			Value: "CurrentMemoryLimit",
		},
		{
			Cell:  "H1",
			Value: "SuggestedMemoryLimit",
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

func WriteContent(file *excelize.File, namespace, subjectname string, podcpuinfomap map[string]PodCpuInfo, count int) (int, error) {
	for _, podcpuinfo := range podcpuinfomap {
		//suggestedcpulimit, err := GetSuggestedCpuLimit(containercpuinfo)
		//if err != nil {
		//	return err
		//}
		suggestedcpurequestmap := GetHumanReadableCpuRequest(GetSuggestedCpuRequest(podcpuinfo))
		suggestcpulimitmap := GetSuggestedCpuLimit(podcpuinfo)
		// 基于container，如果基于containerinfolists,在多副本时数据重复
		for containername := range podcpuinfo.ContainerMaxCpuUsageMap {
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
					Value: podcpuinfo.ContainerCpuInfoLists[containername].RequestCpu,
				},
				{
					Cell:  fmt.Sprintf("F%d", count),
					Value: suggestedcpurequestmap[containername],
				},
				{
					Cell:  fmt.Sprintf("G%d", count),
					Value: podcpuinfo.ContainerCpuInfoLists[containername].LimitCpu,
				},
				{
					Cell:  fmt.Sprintf("H%d", count),
					Value: suggestcpulimitmap[containername],
				},
				{
					Cell:  fmt.Sprintf("I%d", count),
					Value: CalcuateCpuWasteByUnit(podcpuinfomap),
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
