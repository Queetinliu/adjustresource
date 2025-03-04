package pkg

import (
	"fmt"
	"os"
	"time"

	"github.com/xuri/excelize/v2"
)

const (
	excelpath = "/root/k8scpuadjust"
)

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
	// set headers
	cellvaluelists := []CellValue{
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
			Value: "CurrentCpuRequest",
		},
		{
			Cell:  "F1",
			Value: "SuggestedCpuRequest",
		},
		{
			Cell:  "G1",
			Value: "CurrentCpuLimit",
		},
		{
			Cell:  "H1",
			Value: "SuggestedCpuLimit",
		},
	}
	for _, cellvalue := range cellvaluelists {
		err := f.SetCellValue("Sheet1", cellvalue.Cell, cellvalue.Value)
		if err != nil {
			return err
		}
	}
	//err = f.SetCellValue("Sheet1", "A1", "ID")
	//if err != nil {
	//	return err
	//}
	count := 2
	for _, namespacecpuinfo := range namespacecpuinfolists {
		for _, deploymentcpuinfo := range namespacecpuinfo.DeploymentCpuInfoLists {
			for _, podcpuinfo := range deploymentcpuinfo.podCpuInfoLists {
				//suggestedcpulimit, err := GetSuggestedCpuLimit(containercpuinfo)
				//if err != nil {
				//	return err
				//}
				suggestedcpurequestmap := GetSuggestedCpuRequest(podcpuinfo)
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
							Value: namespacecpuinfo.NamespaceName,
						},
						{
							Cell:  fmt.Sprintf("C%d", count),
							Value: deploymentcpuinfo.DeploymentName,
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
					}

					for _, cellvalue := range cellvaluelists {
						err := f.SetCellValue("Sheet1", cellvalue.Cell, cellvalue.Value)
						if err != nil {
							return err
						}

					}
					count++

				}
				break
			}
		}
		for _, statefulsetcpuinfo := range namespacecpuinfo.StateFulSetCpuInfoLists {
			for _, podcpuinfo := range statefulsetcpuinfo.PodCpuInfoLists {
				//suggestedcpulimit, err := GetSuggestedCpuLimit(containercpuinfo)
				//if err!= nil {
				//	return err
				//}
				suggestedcpurequestmap := GetSuggestedCpuRequest(podcpuinfo)
				suggestcpulimitmap := GetSuggestedCpuLimit(podcpuinfo)
				for containername := range podcpuinfo.ContainerMaxCpuUsageMap {
					cellvaluelists := []CellValue{
						{
							Cell:  fmt.Sprintf("A%d", count),
							Value: count,
						},
						{
							Cell:  fmt.Sprintf("B%d", count),
							Value: namespacecpuinfo.NamespaceName,
						},
						{
							Cell:  fmt.Sprintf("C%d", count),
							Value: statefulsetcpuinfo.StateFulSetName,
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
					}

					for _, cellvalue := range cellvaluelists {
						err := f.SetCellValue("Sheet1", cellvalue.Cell, cellvalue.Value)
						if err != nil {
							return err
						}

					}
					count++

				}
				break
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

type CellValue struct {
	Cell  string
	Value interface{}
}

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
	// set headers
	cellvaluelists := []CellValue{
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
			Value: "CurrentCpuRequest",
		},
		{
			Cell:  "F1",
			Value: "SuggestedCpuRequest",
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
	for _, cellvalue := range cellvaluelists {
		err := f.SetCellValue("Sheet1", cellvalue.Cell, cellvalue.Value)
		if err != nil {
			return err
		}
	}
	//err = f.SetCellValue("Sheet1", "A1", "ID")
	//if err != nil {
	//	return err
	//}
	count := 2
	for _, wastecpuinfounit := range wastecpuinfounitlists {
		for _, podcpuinfo := range wastecpuinfounit.PodCpuInfoLists {
			for containername := range podcpuinfo.ContainerMaxCpuUsageMap {
				//suggestedcpulimit, err := GetSuggestedCpuLimit(containercpuinfo)
				//if err!= nil {
				//	return err
				//}
				suggestedcpurequestmap := GetSuggestedCpuRequest(podcpuinfo)
				suggestcpulimitmap := GetSuggestedCpuLimit(podcpuinfo)
				cellvaluelists := []CellValue{
					{
						Cell:  fmt.Sprintf("A%d", count),
						Value: count - 1,
					},
					{
						Cell:  fmt.Sprintf("B%d", count),
						Value: wastecpuinfounit.NamespaceName,
					},
					{
						Cell:  fmt.Sprintf("C%d", count),
						Value: wastecpuinfounit.SubjectName,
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
						Value: wastecpuinfounit.WastedCpu,
					},
				}
				for _, cellvalue := range cellvaluelists {
					err := f.SetCellValue("Sheet1", cellvalue.Cell, cellvalue.Value)
					if err != nil {
						return err
					}
				}
				count++
			}
			break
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
