package pkg

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gocarina/gocsv"
	"github.com/prometheus/client_golang/api"
	prometheusv1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/rs/zerolog"
	excelize "github.com/xuri/excelize/v2"
	"golang.org/x/sync/errgroup"
	k8sapierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/util/homedir"
)

// 定义各个prometheus的url地址
const (
	dce4vm_prometheus_url   = "http://30.1.64.244:30072"
	dce4qc_prometheus_url   = "http://10.1.77.249:30072"
	dce4prod_prometheus_url = "http://10.2.67.244:30072"
	dce4dr_prometheus_url   = "http://30.2.67.244:30072"
	tcs_prometheus_url      = "infrastore.yunapi3.tcs.tcstest.z-bank.com"
	tcs_prod_prometheus_url = "infrastore.yunapi3.tcsprod.z-bank.com"

	//WasteUnitTopN = 9
)

// 定义集群与prometheus url的映射关系
var clusterctxprometheusmap = make(map[string]string)

func init() {
	clusterctxprometheusmap["dce4-vm"] = dce4vm_prometheus_url
	clusterctxprometheusmap["dce4-qc"] = dce4qc_prometheus_url
	clusterctxprometheusmap["dce4-prod"] = dce4prod_prometheus_url
	clusterctxprometheusmap["dce4-dr"] = dce4dr_prometheus_url
	clusterctxprometheusmap["tcs"] = tcs_prometheus_url
	clusterctxprometheusmap["tcs-prod"] = tcs_prod_prometheus_url
}

var excludenamespaces = []string{"dce-system", "demo", "devops", "dx-insight", "kube-system"}

var currcenttime = time.Now().Format("20060102150405")

const (
	Queryfile = iota + 1
	QueryWorkLoad
	QueryNamespace
	QueryAll
)

var QueryType int

func QueryAndWrite() error {
	// use flag to get namespace name and cluster name
	zerolog.SetGlobalLevel(zerolog.DebugLevel)
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	clusterctx := flag.String("c", "dce4-prod", "specific the cluster name,can only be one of dce4-vm,dce4-qc,dce4-prod,dce4-dr,tcs,tcs-prod")
	reporttype := flag.String("t", "cpu", "specific the type of resource to report,can  be cpu or memory or both")
	wastetopn := flag.Int("n", 9, "specific the top N waste resource to report")
	namespace := flag.String("ns", "", "specific the namespace to report")
	workload := flag.String("w", "", "specific the workload to report,if you want to specific multiple workloads, please separate them with comma, for example: -w nginx,node-exporter")
	queryfile := flag.String("f", "", "please specific the query file include it's full path to report")

	//如果Kubeconfig放在别处定义，会出现flag.Parse()出现在参数定义之前，会出现各种问题。
	var kubeconfig *string
	if home := homedir.HomeDir(); home != "" {
		kubeconfig = flag.String("kubeconfig", filepath.Join(home, ".kube", "allclusters.kubeconfig"), "(optional) absolute path to the kubeconfig file")
	} else {
		kubeconfig = flag.String("kubeconfig", "", "absolute path to the kubeconfig file")
	}
	flag.Parse()

	if *clusterctx == "" || *reporttype == "" {
		return fmt.Errorf("cluster name and report type must be specified")
	}

	clientset, err := GetClientSet(*clusterctx, *kubeconfig)
	if err != nil {
		return err
	}
	prometheusapi, err := GetPrometheusAPi(*clusterctx)
	if err != nil {
		return err
	}

	ctx := context.Background()

	namespaces, err := GetNamespaces(clientset)
	if err != nil {
		return err
	}
	switch *reporttype {
	case "cpu":
		switch {
		case *queryfile != "":
			return getqueryfilecpu(ctx, clientset, prometheusapi, clusterctx, queryfile, wastetopn, "", "")

		case *workload != "":
			return getworkloadcpu(ctx, clientset, prometheusapi, clusterctx, namespace, workload, wastetopn, "", "")

		case *namespace != "":
			return getnamespacecpu(ctx, clientset, prometheusapi, clusterctx, namespace, wastetopn, "", "")
		default:
			return getallnamespacescpu(ctx, clientset, prometheusapi, clusterctx, namespaces, wastetopn, "", "")
		}

	case "memory":
		switch {
		case *queryfile != "":
			return getqueryfilememory(ctx, clientset, prometheusapi, clusterctx, queryfile, wastetopn, "", "")

		case *workload != "":
			return getworkloadmemory(ctx, clientset, prometheusapi, clusterctx, namespace, workload, wastetopn, "", "")

		case *namespace != "":
			return getnamespacememory(ctx, clientset, prometheusapi, clusterctx, namespace, wastetopn, "", "")
		default:
			return getallnamespacesmemory(ctx, clientset, prometheusapi, clusterctx, namespaces, wastetopn, "", "")
		}

	case "both":
		switch {
		case *queryfile != "":
			filename := fmt.Sprintf("%s-%s-%s-%s.xlsx", *clusterctx, currcenttime, "both", filepath.Base(*queryfile))
			memoryunitlists, err := GetSuggestResourceByFile[*ContainerMemoryResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *queryfile, "memory")
			if err != nil {
				return err
			}
			sortedmemunitlists := SortByUnitResourceWaste(memoryunitlists, false, *wastetopn)
			cpuunitlists, err := GetSuggestResourceByFile[*ContainerCpuResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *queryfile, "cpu")
			if err != nil {
				return err
			}
			sortedcpuunitlists := SortByUnitResourceWaste(cpuunitlists, false, *wastetopn)
			combinedunits, contenttype, err := CombineCpuAndMemoryUnitResourceInfo(sortedmemunitlists, sortedcpuunitlists)
			if err != nil {
				return err
			}
			err = WriteCombinedCpuAndMemoryInfoToExcel(filename, "", combinedunits, contenttype)
			if err != nil {
				return err
			}
			return nil

			// // 对于不是all的情况，cpu和memory都写在同一个sheet中
			// err := getqueryfilecpu(ctx, clientset, prometheusapi, clusterctx, queryfile, wastetopn, filename, "Cpu")
			// if err != nil {
			// 	return err
			// }
			// err = deleteDefaultSheet(filename)
			// if err != nil {
			// 	// log the error but don't fail the operation
			// 	zerolog.Ctx(ctx).Error().Err(err).Msg("failed to delete default sheet")
			// }
			// err = getqueryfilememory(ctx, clientset, prometheusapi, clusterctx, queryfile, wastetopn, filename, "Memory")
			// if err != nil {
			// 	return err
			// }

			// return nil
		case *workload != "":
			filename := fmt.Sprintf("%s-%s-%s.xlsx", *clusterctx, currcenttime, "both")

			memoryunitlists, err := getworkloadmemoryunitreslists(ctx, clientset, prometheusapi, clusterctx, namespace, workload)
			if err != nil {
				return err
			}
			sortedmemunitlists := SortByUnitResourceWaste(memoryunitlists, false, *wastetopn)
			cpuunitlists, err := getworkloadcpuunitreslists(ctx, clientset, prometheusapi, clusterctx, namespace, workload)
			if err != nil {
				return err
			}
			sortedcpuunitlists := SortByUnitResourceWaste(cpuunitlists, false, *wastetopn)
			combinedunits, contenttype, err := CombineCpuAndMemoryUnitResourceInfo(sortedmemunitlists, sortedcpuunitlists)
			if err != nil {
				return err
			}
			err = WriteCombinedCpuAndMemoryInfoToExcel(filename, "", combinedunits, contenttype)
			if err != nil {
				return err
			}
			return nil

			// err := getworkloadcpu(ctx, clientset, prometheusapi, clusterctx, namespace, workload, wastetopn, filename, "Cpu")
			// if err != nil {
			// 	return err
			// }
			// err = deleteDefaultSheet(filename)
			// if err != nil {
			// 	// log the error but don't fail the operation
			// 	zerolog.Ctx(ctx).Error().Err(err).Msg("failed to delete default sheet")
			// }
			// err = getworkloadmemory(ctx, clientset, prometheusapi, clusterctx, namespace, workload, wastetopn, filename, "Memory")
			// if err != nil {
			// 	return err
			// }
			// return nil
		case *namespace != "":
			filename := fmt.Sprintf("%s-%s-%s-%s.xlsx", *clusterctx, currcenttime, "both", *namespace)

			memoryunitlists, err := QueryNamespaceResouce[*ContainerMemoryResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *namespace, "memory")
			if err != nil {
				return err
			}
			sortedmemunitlists := SortByUnitResourceWaste(memoryunitlists, false, *wastetopn)
			cpuunitlists, err := QueryNamespaceResouce[*ContainerCpuResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *namespace, "cpu")
			if err != nil {
				return err
			}
			sortedcpuunitlists := SortByUnitResourceWaste(cpuunitlists, false, *wastetopn)
			combinedunits, contenttype, err := CombineCpuAndMemoryUnitResourceInfo(sortedmemunitlists, sortedcpuunitlists)
			if err != nil {
				return err
			}
			err = WriteCombinedCpuAndMemoryInfoToExcel(filename, "", combinedunits, contenttype)
			if err != nil {
				return err
			}
			return nil

			// err := getnamespacecpu(ctx, clientset, prometheusapi, clusterctx, namespace, wastetopn, filename, "Cpu")
			// if err != nil {
			// 	return err
			// }
			// err = deleteDefaultSheet(filename)
			// if err != nil {
			// 	// log the error but don't fail the operation
			// 	zerolog.Ctx(ctx).Error().Err(err).Msg("failed to delete default sheet")
			// }
			// err = getnamespacememory(ctx, clientset, prometheusapi, clusterctx, namespace, wastetopn, filename, "Memory")
			// if err != nil {
			// 	return err
			// }
			// return nil
		default:
			// 如果是获取cpu和memory的综合报告，则需要将cpu和memory的数据合并到一个sheet中展示，同时保留cpu部分
			filename := fmt.Sprintf("%s-%s-%s-all.xlsx", *clusterctx, currcenttime, "both")
			// get memory and cpu wasted units and combine them into one sheet
			allnsmemoryunitlists, err := QueryAllNamespacesResouce[*ContainerMemoryResourceInfo](ctx, clientset, prometheusapi, *clusterctx, namespaces, "memory")
			if err != nil {
				return err
			}
			sortedallnsmemlists := SortByUnitResourceWaste(allnsmemoryunitlists, true, *wastetopn)
			allnscpuunitlists, err := QueryAllNamespacesResouce[*ContainerCpuResourceInfo](ctx, clientset, prometheusapi, *clusterctx, namespaces, "cpu")
			if err != nil {
				return err
			}
			sortedallcpulists := SortByUnitResourceWaste(allnscpuunitlists, true, *wastetopn)

			combinedunits, contenttype, err := CombineCpuAndMemoryUnitResourceInfo(sortedallnsmemlists, sortedallcpulists)
			if err != nil {
				return err
			}
			err = WriteCombinedCpuAndMemoryInfoToExcel(filename, "", combinedunits, contenttype)
			if err != nil {
				return err
			}
			return nil

			// err := getallnamespacescpu(ctx, clientset, prometheusapi, clusterctx, namespaces, wastetopn, filename, "Cpu")
			// if err != nil {
			// 	return err
			// }
			// err = deleteDefaultSheet(filename)
			// if err != nil {
			// 	// log the error but don't fail the operation
			// 	zerolog.Ctx(ctx).Error().Err(err).Msg("failed to delete default sheet")
			// }
			// err = getallnamespacescpu(ctx, clientset, prometheusapi, clusterctx, namespaces, wastetopn, filename, "Cpu")
			// if err != nil {
			// 	return err
			// }
			// return nil

		}
	default:
		return fmt.Errorf("the report type is not supported,only cpu and memory are supported")
	}

}

func deleteDefaultSheet(filename string) error {
	fullPath := fmt.Sprintf("/root/k8scpuadjust/%s", filename)
	f, err := excelize.OpenFile(fullPath)
	if err != nil {
		return err
	}
	defer f.Close()
	int, err := f.GetSheetIndex("Sheet1")
	if err != nil {
		return err
	}
	if int != -1 {
		f.DeleteSheet("Sheet1")
	}
	return f.Save()
}

func getallnamespacesmemory(ctx context.Context, clientset *kubernetes.Clientset, prometheusapi prometheusv1.API, clusterctx *string, namespaces []string, wastetopn *int, excelfilename, sheetname string) error {
	// 4. 如果都没有值，则针对所有namespace进行查询，查询语句使用默认的模版
	allnamespaceswasteunitresinfolists, err := QueryAllNamespacesResouce[*ContainerMemoryResourceInfo](ctx, clientset, prometheusapi, *clusterctx, namespaces, "memory")
	if err != nil {
		return err
	}
	if excelfilename == "" {
		excelfilename = fmt.Sprintf("%s-%s-%s-all.xlsx", *clusterctx, currcenttime, "memory")
	}
	sortedunitreslists := SortByUnitResourceWaste(allnamespaceswasteunitresinfolists, true, *wastetopn)
	err = WriteExcel(excelfilename, sheetname, sortedunitreslists)
	if err != nil {
		return fmt.Errorf("error writing Memory by unit Excel: %w for all namespaces", err)
	}
	return nil
	// memorybyunit := GetWasteMemoryByUnit(sortedunitreslists, *wastetopn, true)
	// err = memorybyunit.WriteExcel(excelfilename, sheetname)
	// if err != nil {
	// 	return fmt.Errorf("error writing Memory by unit Excel: %w for all namespaces", err)
	// }
	// return nil
}

func getallnamespacescpu(ctx context.Context, clientset *kubernetes.Clientset, prometheusapi prometheusv1.API, clusterctx *string, namespaces []string, wastetopn *int, excelfilename, sheetname string) error {
	// 4. 如果都没有值，则针对所有namespace进行查询，查询语句使用默认的模版
	allnamespaceswasteunitresinfolists, err := QueryAllNamespacesResouce[*ContainerCpuResourceInfo](ctx, clientset, prometheusapi, *clusterctx, namespaces, "cpu")
	if err != nil {
		return err
	}
	if excelfilename == "" {
		excelfilename = fmt.Sprintf("%s-%s-%s-all.xlsx", *clusterctx, currcenttime, "cpu")
	}
	sortedunitreslists := SortByUnitResourceWaste(allnamespaceswasteunitresinfolists, true, *wastetopn)
	err = WriteExcel(excelfilename, sheetname, sortedunitreslists)
	if err != nil {
		return fmt.Errorf("error writing CPU by unit Excel: %w for all namespaces", err)
	}
	return nil

	// cpubyunit := GetWasteCpuByUnit(sortedunitreslists, *wastetopn, true)
	// err = cpubyunit.WriteExcel(excelfilename, sheetname)
	// if err != nil {
	// 	return fmt.Errorf("error writing CPU by unit Excel: %w for all namespaces", err)
	// }
	// return nil
}

func getworkloadmemoryunitreslists(ctx context.Context, clientset *kubernetes.Clientset, prometheusapi prometheusv1.API, clusterctx *string, namespace *string, workload *string) ([]UnitResourceInfo[*ContainerMemoryResourceInfo], error) {
	if *namespace == "" {
		return nil, fmt.Errorf("namespace must be specified when workload is specified")
	}
	workloadwasteinfounitlists := make([]UnitResourceInfo[*ContainerMemoryResourceInfo], 0)
	if strings.Contains(*workload, ",") {
		workloads := strings.Split(*workload, ",")
		for _, wl := range workloads {
			wl = strings.TrimSpace(wl)
			unitwasteresinfo, err := QueryNamespaceWorkloadResouce[*ContainerMemoryResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *namespace, wl, "memory")
			if err != nil {
				return nil, err
			}
			workloadwasteinfounitlists = append(workloadwasteinfounitlists, unitwasteresinfo)

		}
	} else {
		unitwasteresinfo, err := QueryNamespaceWorkloadResouce[*ContainerMemoryResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *namespace, *workload, "memory")
		if err != nil {
			return nil, err
		}
		workloadwasteinfounitlists = append(workloadwasteinfounitlists, unitwasteresinfo)
	}
	return workloadwasteinfounitlists, nil
}

func getworkloadmemory(ctx context.Context, clientset *kubernetes.Clientset, prometheusapi prometheusv1.API, clusterctx *string, namespace *string, workload *string, wastetopn *int, excelfilename, sheetname string) error {
	workloadwasteinfounitlists, err := getworkloadmemoryunitreslists(ctx, clientset, prometheusapi, clusterctx, namespace, workload)
	if err != nil {
		return err
	}
	if excelfilename == "" {
		excelfilename = fmt.Sprintf("%s-%s-%s-%s.xlsx", *clusterctx, currcenttime, "memory", *namespace)
	}
	memoryunitlists := SortByUnitResourceWaste(workloadwasteinfounitlists, false, *wastetopn)
	err = WriteExcel(excelfilename, sheetname, memoryunitlists)
	if err != nil {
		return fmt.Errorf("error writing Memory by unit Excel: %w for namespace %s and workload %s", err, *namespace, *workload)
	}
	return nil
	// memorybyunit := GetWasteMemoryByUnit(workloadwasteinfounitlists, *wastetopn, false)
	// err = memorybyunit.WriteExcel(excelfilename, sheetname)
	// if err != nil {
	// 	return fmt.Errorf("error writing Memory by unit Excel: %w for namespace %s and workload %s", err, *namespace, *workload)
	// }

	// return nil
}

func getworkloadcpuunitreslists(ctx context.Context, clientset *kubernetes.Clientset, prometheusapi prometheusv1.API, clusterctx *string, namespace *string, workload *string) ([]UnitResourceInfo[*ContainerCpuResourceInfo], error) {
	if *namespace == "" {
		return nil, fmt.Errorf("namespace must be specified when workload is specified")
	}
	workloadwasteinfounitlists := make([]UnitResourceInfo[*ContainerCpuResourceInfo], 0)
	if strings.Contains(*workload, ",") {
		workloads := strings.Split(*workload, ",")
		for _, wl := range workloads {
			wl = strings.TrimSpace(wl)
			unitwasteresinfo, err := QueryNamespaceWorkloadResouce[*ContainerCpuResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *namespace, wl, "cpu")
			if err != nil {
				return nil, err
			}
			workloadwasteinfounitlists = append(workloadwasteinfounitlists, unitwasteresinfo)

		}
	} else {
		unitwasteresinfo, err := QueryNamespaceWorkloadResouce[*ContainerCpuResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *namespace, *workload, "cpu")
		if err != nil {
			return nil, err
		}
		workloadwasteinfounitlists = append(workloadwasteinfounitlists, unitwasteresinfo)
	}
	return workloadwasteinfounitlists, nil
}

func getworkloadcpu(ctx context.Context, clientset *kubernetes.Clientset, prometheusapi prometheusv1.API, clusterctx *string, namespace *string, workload *string, wastetopn *int, excelfilename, sheetname string) error {
	workloadwasteinfounitlists, err := getworkloadcpuunitreslists(ctx, clientset, prometheusapi, clusterctx, namespace, workload)
	if err != nil {
		return err
	}
	if excelfilename == "" {
		excelfilename = fmt.Sprintf("%s-%s-%s-%s.xlsx", *clusterctx, currcenttime, "cpu", *namespace)
	}
	sortedworkloadsunits := SortByUnitResourceWaste(workloadwasteinfounitlists, false, *wastetopn)
	err = WriteExcel(excelfilename, sheetname, sortedworkloadsunits)
	if err != nil {
		return fmt.Errorf("error writing CPU by unit Excel: %w for namespace %s and workload %s", err, *namespace, *workload)
	}
	return nil
	// cpubyunit := GetWasteCpuByUnit(workloadwasteinfounitlists, *wastetopn, false)
	// err = cpubyunit.WriteExcel(excelfilename, sheetname)
	// if err != nil {
	// 	return fmt.Errorf("error writing Memory by unit Excel: %w for namespace %s and workload %s", err, *namespace, *workload)
	// }

	// return nil
}

func getnamespacememory(ctx context.Context, clientset *kubernetes.Clientset, prometheusapi prometheusv1.API, clusterctx *string, namespace *string, wastetopn *int, excelfilename, sheetname string) error {
	wasteresinfounitlists, err := QueryNamespaceResouce[*ContainerMemoryResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *namespace, "memory")
	if err != nil {
		return err
	}
	if excelfilename == "" {
		excelfilename = fmt.Sprintf("%s-%s-%s-%s.xlsx", *clusterctx, currcenttime, "memory", *namespace)
	}
	sortedunitreslists := SortByUnitResourceWaste(wasteresinfounitlists, false, *wastetopn)
	err = WriteExcel(excelfilename, sheetname, sortedunitreslists)
	if err != nil {
		return fmt.Errorf("error writing Memory by unit Excel: %w for namespace %s", err, *namespace)
	}
	return nil
	//

	// memorybyunit := GetWasteMemoryByUnit(wasteresinfounitlists, *wastetopn, false)
	// err = memorybyunit.WriteExcel(excelfilename, sheetname)
	// if err != nil {
	// 	return fmt.Errorf("error writing Memory by unit Excel: %w for namespace %s", err, *namespace)
	// }
	// return nil
}

func getnamespacecpu(ctx context.Context, clientset *kubernetes.Clientset, prometheusapi prometheusv1.API, clusterctx *string, namespace *string, wastetopn *int, excelfilename, sheetname string) error {
	wasteresinfounitlists, err := QueryNamespaceResouce[*ContainerCpuResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *namespace, "cpu")
	if err != nil {
		return err
	}
	if excelfilename == "" {
		excelfilename = fmt.Sprintf("%s-%s-%s-%s.xlsx", *clusterctx, currcenttime, "cpu", *namespace)
	}
	sortedunitreslists := SortByUnitResourceWaste(wasteresinfounitlists, false, *wastetopn)
	err = WriteExcel(excelfilename, sheetname, sortedunitreslists)
	if err != nil {
		return fmt.Errorf("error writing CPU by unit Excel: %w for namespace %s", err, *namespace)
	}
	return nil
	//
	// cpubyunit := GetWasteCpuByUnit(wasteresinfounitlists, *wastetopn, false)
	// err = cpubyunit.WriteExcel(excelfilename, sheetname)
	// if err != nil {
	// 	return fmt.Errorf("error writing CPU by unit Excel: %w for namespace %s", err, *namespace)
	// }
	// return nil
}

func getqueryfilecpu(ctx context.Context, clientset *kubernetes.Clientset, prometheusapi prometheusv1.API, clusterctx *string, queryfile *string, wastetopn *int, excelfilename, sheetname string) error {

	// 针对不同输入参数，获取不同的unitresourceinfolist
	// 1. 如果namespace,workload和queryfile都有值，则针对特定的namespace和workload进行查询，查询语句从queryfile中获取
	wasteresinfounitlists, err := GetSuggestResourceByFile[*ContainerCpuResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *queryfile, "cpu")
	if err != nil {
		return err
	}
	if excelfilename == "" {
		excelfilename = fmt.Sprintf("%s-%s-%s-%s.xlsx", *clusterctx, currcenttime, "cpu", filepath.Base(*queryfile))
	}
	sortedunitreslists := SortByUnitResourceWaste(wasteresinfounitlists, false, *wastetopn)
	err = WriteExcel(excelfilename, sheetname, sortedunitreslists)
	if err != nil {
		return fmt.Errorf("error writing CPU by unit Excel: %w", err)
	}
	return nil
	//
	// cpubyunit := GetWasteCpuByUnit(wasteresinfounitlists, *wastetopn, false)
	// err = cpubyunit.WriteExcel(excelfilename, sheetname)
	// if err != nil {
	// 	return fmt.Errorf("error writing CPU by unit Excel: %w", err)
	// }

	// return nil
}
func getqueryfilememory(ctx context.Context, clientset *kubernetes.Clientset, prometheusapi prometheusv1.API, clusterctx *string, queryfile *string, wastetopn *int, excelfilename, sheetname string) error {
	// 针对不同输入参数，获取不同的unitresourceinfolist
	// 1. 如果namespace,workload和queryfile都有值，则针对特定的namespace和workload进行查询，查询语句从queryfile中获取
	wasteresinfounitlists, err := GetSuggestResourceByFile[*ContainerMemoryResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *queryfile, "memory")
	if err != nil {
		return err
	}
	if excelfilename == "" {
		excelfilename = fmt.Sprintf("%s-%s-%s-%s.xlsx", *clusterctx, currcenttime, "memory", filepath.Base(*queryfile))
	}
	sortedunitreslists := SortByUnitResourceWaste(wasteresinfounitlists, false, *wastetopn)
	err = WriteExcel(excelfilename, sheetname, sortedunitreslists)
	if err != nil {
		return fmt.Errorf("error writing Memory by unit Excel: %w", err)
	}
	return nil

	// memorybyunit := GetWasteMemoryByUnit(wasteresinfounitlists, *wastetopn, false)
	// err = memorybyunit.WriteExcel(excelfilename, sheetname)
	// if err != nil {
	// 	return fmt.Errorf("error writing CPU by unit Excel: %w", err)
	// }

	// return nil
}

func QueryAllNamespacesResouce[T ResourceInfo](ctx context.Context, clientset *kubernetes.Clientset, prometheusapi prometheusv1.API, clusterctx string, namespaces []string, resourcetype string) ([]UnitResourceInfo[T], error) {

	allnamespacesunitresourceinfolist := make([]UnitResourceInfo[T], 0)
	nseg, nsegctx := errgroup.WithContext(ctx)
	nseg.SetLimit(concurrentlimit)
	nsmu := &sync.Mutex{}
	for _, ns := range namespaces {
		ns := ns
		// define a sync.map for the unitresmap
		// unitresourcemap := make(map[string]UnitResourceInfo[T])
		// var syncunitresmap sync.Map
		nseg.Go(func() error {
			// exclude some namespaces
			if slices.Contains(excludenamespaces, ns) {
				return nil
			}
			namespaceunitresourceinfolist, err := QueryNamespaceResouce[T](nsegctx, clientset, prometheusapi, clusterctx, ns, resourcetype)
			if err != nil {
				return err
			}
			nsmu.Lock()
			allnamespacesunitresourceinfolist = append(allnamespacesunitresourceinfolist, namespaceunitresourceinfolist...)
			nsmu.Unlock()
			return nil

		})
	}
	err := nseg.Wait()
	if err != nil {
		return nil, err
	}
	return allnamespacesunitresourceinfolist, nil
}

func QueryNamespaceResouce[T ResourceInfo](ctx context.Context, clientset *kubernetes.Clientset, prometheusapi prometheusv1.API, clusterctx string, namespace string, resourcetype string) ([]UnitResourceInfo[T], error) {
	unitresourceinfolist := make([]UnitResourceInfo[T], 0)
	processwdparams := ProcessWorkloadParams{
		PrometheusApi: prometheusapi,
		ClusterCtx:    clusterctx,
		Clientset:     clientset,
		Ctx:           ctx,
		Namespace:     namespace,
	}
	eg, egctx := errgroup.WithContext(ctx)
	eg.SetLimit(concurrentlimit)
	mu := &sync.Mutex{}

	eg.Go(func() error {
		deployments, err := clientset.AppsV1().Deployments(namespace).List(egctx, metav1.ListOptions{})
		if err != nil {
			return err
		}

		deploymentsUnitResourceInfo, err := processresouce[T](egctx, *deployments, resourcetype, processwdparams)
		if err != nil {
			return err
		}
		mu.Lock()
		unitresourceinfolist = append(unitresourceinfolist, deploymentsUnitResourceInfo...)
		mu.Unlock()
		return nil

	})
	eg.Go(func() error {

		statefulsets, err := clientset.AppsV1().StatefulSets(namespace).List(egctx, metav1.ListOptions{})
		if err != nil {
			return err
		}
		statefulsetsUnitResourceInfo, err := processresouce[T](egctx, *statefulsets, resourcetype, processwdparams)
		if err != nil {
			return err
		}
		mu.Lock()
		unitresourceinfolist = append(unitresourceinfolist, statefulsetsUnitResourceInfo...)
		mu.Unlock()
		return nil
	})

	eg.Go(func() error {
		daemonsets, err := clientset.AppsV1().DaemonSets(namespace).List(egctx, metav1.ListOptions{})
		if err != nil {
			return err
		}
		daemonsetsUnitResourceInfo, err := processresouce[T](egctx, *daemonsets, resourcetype, processwdparams)
		if err != nil {
			return err
		}
		mu.Lock()
		unitresourceinfolist = append(unitresourceinfolist, daemonsetsUnitResourceInfo...)
		mu.Unlock()
		return nil
	})
	err := eg.Wait()
	if err != nil {
		return nil, err
	}

	if len(unitresourceinfolist) == 0 {
		return nil, err
	}
	return unitresourceinfolist, nil

}

func QueryNamespaceWorkloadResouce[T ResourceInfo](ctx context.Context, clientset *kubernetes.Clientset, prometheusapi prometheusv1.API, clusterctx string, namespace string, workloadname string, resourcetype string) (UnitResourceInfo[T], error) {

	workload, err := GetWorkload(clientset, namespace, workloadname, ctx)
	if err != nil {
		return UnitResourceInfo[T]{}, err
	}
	processwdparams := ProcessWorkloadParams{
		PrometheusApi: prometheusapi,
		ClusterCtx:    clusterctx,
		Clientset:     clientset,
		Ctx:           ctx,
		WorkLoad:      workload,
		Namespace:     namespace,
	}
	unitresourceinfo, err := processWorkloadResource(processwdparams, resourcetype)
	if err != nil {
		return UnitResourceInfo[T]{}, err
	}
	typedUnitResourceInfo, ok := unitresourceinfo.(UnitResourceInfo[T])
	if !ok {
		return UnitResourceInfo[T]{}, fmt.Errorf("unexpected type for unit resource info: %T", unitresourceinfo)
	}
	return typedUnitResourceInfo, nil
}

func GetWorkload(clientset *kubernetes.Clientset, namespace string, workload string, ctx context.Context) (interface{}, error) {
	deployment, err := clientset.AppsV1().Deployments(namespace).Get(ctx, workload, metav1.GetOptions{})
	if err != nil {
		// if the error is not found, return nil
		if k8sapierrors.IsNotFound(err) {
			// maybe it's statefulset
			statefulset, err := clientset.AppsV1().StatefulSets(namespace).Get(ctx, workload, metav1.GetOptions{})
			if err != nil {
				// if the error is not found, return nil
				if k8sapierrors.IsNotFound(err) {
					// maybe it's daemonset
					daemonset, err := clientset.AppsV1().DaemonSets(namespace).Get(ctx, workload, metav1.GetOptions{})
					if err != nil {
						return nil, err
					}
					return *daemonset, nil
				}
				return nil, err
			}
			return *statefulset, nil
		}
	}
	return *deployment, nil
}

type WithoutMemoryLimitK8s struct {
	Namespace     string `csv:"namespace"`
	WorkloadType  string `csv:"workloadtype"`
	WorkloadName  string `csv:"workloadname"`
	ContainerName string `csv:"containername"`
}

func GetSuggestResourceByFile[T ResourceInfo](ctx context.Context, clientset *kubernetes.Clientset, prometheusapi prometheusv1.API, clusterctx string, file string, resourcetype string) ([]UnitResourceInfo[T], error) {
	clientsFile, err := os.OpenFile(file, os.O_RDWR|os.O_CREATE, os.ModePerm)
	if err != nil {
		return nil, err
	}
	defer clientsFile.Close()

	workloads := []*WithoutMemoryLimitK8s{}

	if err := gocsv.UnmarshalFile(clientsFile, &workloads); err != nil { // Load clients from file
		return nil, err
	}
	//processworkloads := make([]interface{}, 0)

	UnitResourceInfoList := make([]UnitResourceInfo[T], 0)
	// get the workload resource info
	eg, egctx := errgroup.WithContext(context.Background())
	eg.SetLimit(concurrentlimit)
	mu := &sync.Mutex{}

	for _, workload := range workloads {
		foundworkload, err := GetWorkload(clientset, workload.Namespace, workload.WorkloadName, ctx)
		if err != nil {
			return nil, err
		}
		eg.Go(func() error {
			unitresinfo, err := processWorkloadResource(ProcessWorkloadParams{
				PrometheusApi: prometheusapi,
				ClusterCtx:    clusterctx,
				Clientset:     clientset,
				Ctx:           egctx,
				WorkLoad:      foundworkload,
				Namespace:     workload.Namespace,
			}, resourcetype)
			if err != nil {
				return err
			}
			typedUnitResourceInfo, ok := unitresinfo.(UnitResourceInfo[T])
			if !ok {
				return fmt.Errorf("unexpected type for unit resource info: %T", unitresinfo)
			}
			mu.Lock()
			UnitResourceInfoList = append(UnitResourceInfoList, typedUnitResourceInfo)
			mu.Unlock()
			return nil
		})
	}
	err = eg.Wait()
	if err != nil {
		return nil, err
	}
	return UnitResourceInfoList, nil
}

func GetNamespaces(clientset *kubernetes.Clientset) ([]string, error) {
	nslist, err := clientset.CoreV1().Namespaces().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	namespaces := make([]string, 0)
	for _, ns := range nslist.Items {
		namespaces = append(namespaces, ns.Name)
	}
	return namespaces, nil
}

func GetPrometheusAPi(clusterctx string) (prometheusv1.API, error) {
	promClient, err := api.NewClient(api.Config{
		Address: clusterctxprometheusmap[clusterctx],
	})
	if err != nil {
		return nil, err
	}
	return prometheusv1.NewAPI(promClient), nil

}
