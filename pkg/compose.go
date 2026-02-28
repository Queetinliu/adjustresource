package pkg

import (
	"context"
	"flag"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/rs/zerolog"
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

func QueryAndWrite() error {
	// use flag to get namespace name and cluster name
	zerolog.SetGlobalLevel(zerolog.DebugLevel)
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	clusterctx := flag.String("c", "dce4-prod", "specific the cluster name,can only be one of dce4-vm,dce4-qc,dce4-prod,dce4-dr,tcs,tcs-prod")
	reporttype := flag.String("t", "cpu", "specific the type of resource to report,can only be cpu or memory")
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
			// 针对不同输入参数，获取不同的unitresourceinfolist
			// 1. 如果namespace,workload和queryfile都有值，则针对特定的namespace和workload进行查询，查询语句从queryfile中获取
			wasteresinfounitlists, err := GetSuggestResourceByFile[*ContainerCpuResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *queryfile, *reporttype)
			if err != nil {
				return err
			}
			byunitfilename := fmt.Sprintf("%s-%s-%s-%s.xlsx", *clusterctx, currcenttime, *reporttype, filepath.Base(*queryfile))
			cpubyunit := GetWasteCpuByUnit(wasteresinfounitlists, byunitfilename, *wastetopn, false)
			err = cpubyunit.WriteExcel()
			if err != nil {
				return fmt.Errorf("error writing CPU by unit Excel: %w", err)
			}

			return nil

		case *workload != "":
			if *namespace == "" {
				return fmt.Errorf("namespace must be specified when workload is specified")
			}
			workloadwasteinfounitlists := make([]UnitResourceInfo[*ContainerCpuResourceInfo], 0)
			if strings.Contains(*workload, ",") {
				workloads := strings.Split(*workload, ",")
				for _, wl := range workloads {
					wl = strings.TrimSpace(wl)
					unitwasteresinfo, err := QueryNamespaceWorkloadResouce[*ContainerCpuResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *namespace, wl, *reporttype)
					if err != nil {
						return err
					}
					workloadwasteinfounitlists = append(workloadwasteinfounitlists, unitwasteresinfo)

				}
			} else {
				unitwasteresinfo, err := QueryNamespaceWorkloadResouce[*ContainerCpuResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *namespace, *workload, *reporttype)
				if err != nil {
					return err
				}
				workloadwasteinfounitlists = append(workloadwasteinfounitlists, unitwasteresinfo)
			}
			byunitfilename := fmt.Sprintf("%s-%s-%s-%s.xlsx", *clusterctx, currcenttime, *reporttype, *namespace)
			memorybyunit := GetWasteMemoryByUnit(workloadwasteinfounitlists, byunitfilename, *wastetopn, false)
			err = memorybyunit.WriteExcel()
			if err != nil {
				return fmt.Errorf("error writing Memory by unit Excel: %w for namespace %s and workload %s", err, *namespace, *workload)
			}

			return nil

		case *namespace != "":
			wasteresinfounitlists, err := QueryNamespaceResouce[*ContainerCpuResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *namespace, *reporttype)
			if err != nil {
				return err
			}
			byunitfilename := fmt.Sprintf("%s-%s-%s-%s.xlsx", *clusterctx, currcenttime, *reporttype, *namespace)
			cpubyunit := GetWasteCpuByUnit(wasteresinfounitlists, byunitfilename, *wastetopn, false)
			err = cpubyunit.WriteExcel()
			if err != nil {
				return fmt.Errorf("error writing CPU by unit Excel: %w for namespace %s", err, *namespace)
			}
			return nil
		default:

			// 4. 如果都没有值，则针对所有namespace进行查询，查询语句使用默认的模版
			allnamespaceswasteunitresinfolists, err := QueryAllNamespacesResouce[*ContainerCpuResourceInfo](ctx, clientset, prometheusapi, *clusterctx, namespaces, *reporttype)
			if err != nil {
				return err
			}
			byunitfilename := fmt.Sprintf("%s-%s-%s-all.xlsx", *clusterctx, currcenttime, *reporttype)
			cpubyunit := GetWasteCpuByUnit(allnamespaceswasteunitresinfolists, byunitfilename, *wastetopn, true)
			err = cpubyunit.WriteExcel()
			if err != nil {
				return fmt.Errorf("error writing CPU by unit Excel: %w for all namespaces", err)
			}
			return nil
		}

	case "memory":
		switch {
		case *queryfile != "":
			// 针对不同输入参数，获取不同的unitresourceinfolist
			// 1. 如果namespace,workload和queryfile都有值，则针对特定的namespace和workload进行查询，查询语句从queryfile中获取
			wasteresinfounitlists, err := GetSuggestResourceByFile[*ContainerMemoryResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *queryfile, *reporttype)
			if err != nil {
				return err
			}
			byunitfilename := fmt.Sprintf("%s-%s-%s-%s.xlsx", *clusterctx, currcenttime, *reporttype, filepath.Base(*queryfile))
			cpubyunit := GetWasteCpuByUnit(wasteresinfounitlists, byunitfilename, *wastetopn, false)
			err = cpubyunit.WriteExcel()
			if err != nil {
				return fmt.Errorf("error writing CPU by unit Excel: %w", err)
			}

			return nil

		case *workload != "":
			if *namespace == "" {
				return fmt.Errorf("namespace must be specified when workload is specified")
			}
			workloadwasteinfounitlists := make([]UnitResourceInfo[*ContainerMemoryResourceInfo], 0)
			if strings.Contains(*workload, ",") {
				workloads := strings.Split(*workload, ",")
				for _, wl := range workloads {
					wl = strings.TrimSpace(wl)
					unitwasteresinfo, err := QueryNamespaceWorkloadResouce[*ContainerMemoryResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *namespace, wl, *reporttype)
					if err != nil {
						return err
					}
					workloadwasteinfounitlists = append(workloadwasteinfounitlists, unitwasteresinfo)

				}
			} else {
				unitwasteresinfo, err := QueryNamespaceWorkloadResouce[*ContainerMemoryResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *namespace, *workload, *reporttype)
				if err != nil {
					return err
				}
				workloadwasteinfounitlists = append(workloadwasteinfounitlists, unitwasteresinfo)
			}
			byunitfilename := fmt.Sprintf("%s-%s-%s-%s.xlsx", *clusterctx, currcenttime, *reporttype, *namespace)
			memorybyunit := GetWasteMemoryByUnit(workloadwasteinfounitlists, byunitfilename, *wastetopn, false)
			err = memorybyunit.WriteExcel()
			if err != nil {
				return fmt.Errorf("error writing Memory by unit Excel: %w for namespace %s and workload %s", err, *namespace, *workload)
			}

			return nil

		case *namespace != "":
			wasteresinfounitlists, err := QueryNamespaceResouce[*ContainerMemoryResourceInfo](ctx, clientset, prometheusapi, *clusterctx, *namespace, *reporttype)
			if err != nil {
				return err
			}
			byunitfilename := fmt.Sprintf("%s-%s-%s-%s.xlsx", *clusterctx, currcenttime, *reporttype, *namespace)
			memorybyunit := GetWasteMemoryByUnit(wasteresinfounitlists, byunitfilename, *wastetopn, false)
			err = memorybyunit.WriteExcel()
			if err != nil {
				return fmt.Errorf("error writing Memory by unit Excel: %w for namespace %s", err, *namespace)
			}
		default:

			// 4. 如果都没有值，则针对所有namespace进行查询，查询语句使用默认的模版
			allnamespaceswasteunitresinfolists, err := QueryAllNamespacesResouce[*ContainerMemoryResourceInfo](ctx, clientset, prometheusapi, *clusterctx, namespaces, *reporttype)
			if err != nil {
				return err
			}
			byunitfilename := fmt.Sprintf("%s-%s-%s-all.xlsx", *clusterctx, currcenttime, *reporttype)
			memorybyunit := GetWasteMemoryByUnit(allnamespaceswasteunitresinfolists, byunitfilename, *wastetopn, true)
			err = memorybyunit.WriteExcel()
			if err != nil {
				return fmt.Errorf("error writing Memory by unit Excel: %w for all namespaces", err)
			}
		}
	default:
		return fmt.Errorf("the report type is not supported,only cpu and memory are supported")
	}
	return nil

}

// func GetAllNamespacesResourceWaste[T ResourceInfo](clientset *kubernetes.Clientset, clusterctx *string, namespaces []string, resourcetype string, wastetopn int) error {
// 	wasteresinfounitlists, err := QueryAllNamespacesResouce[T](clientset, *clusterctx, namespaces, resourcetype)
// 	if err != nil {
// 		return err
// 	}
// 	// get time with format YYYYMMDDHHMMSS
// 	currcenttime := time.Now().Format("20060102150405")
// 	// save the excel file
// 	// get the resourceinfo type
// 	switch resourcetype {
// 	case "cpu":

// 		byunitfilename := fmt.Sprintf("%s-%s-%s-byunit.xlsx", *clusterctx, currcenttime, resourcetype)
// 		cpubyunit := GetWasteCpuByUnit(wasteresinfounitlists, byunitfilename, wastetopn, true)
// 		err = cpubyunit.WriteExcel()
// 		if err != nil {
// 			return fmt.Errorf("error writing CPU by unit Excel: %w", err)
// 		}

// 		return nil
// 	case "memory":

// 		byunitfilename := fmt.Sprintf("%s-%s-%s-byunit.xlsx", *clusterctx, currcenttime, resourcetype)
// 		memorybyunit := GetWasteMemoryByUnit(wasteresinfounitlists, byunitfilename, wastetopn, true)
// 		err = memorybyunit.WriteExcel()
// 		if err != nil {
// 			return err
// 		}
// 		return nil
// 	default:
// 		return fmt.Errorf("the resource type is not supported")
// 	}
// }

func GetWasteCpuByUnit[T ResourceInfo](wasteresinfounitlists []UnitResourceInfo[T], byunitfilename string, wastetopn int, filtered bool) CpuByUnit {
	wastecpuinfounitlistsTyped := make([]UnitResourceInfo[*ContainerCpuResourceInfo], len(wasteresinfounitlists))
	for i, wasteunitresinfo := range wasteresinfounitlists {
		wasteunitcpuinfo := &UnitResourceInfo[*ContainerCpuResourceInfo]{
			WorkLoad: WorkLoad{
				Name:      wasteunitresinfo.Name,
				Type:      wasteunitresinfo.Type,
				Namespace: wasteunitresinfo.Namespace,
			},
			ContainerMaxResourceUsage: wasteunitresinfo.ContainerMaxResourceUsage,
			Wasted:                    wasteunitresinfo.Wasted,
		}
		podcpuinfomap := make(map[string]PodResourceInfo[*ContainerCpuResourceInfo])
		podcpuinfo := PodResourceInfo[*ContainerCpuResourceInfo]{}
		for podname, podresinfo := range wasteunitresinfo.PodResourceInfoLists {
			containercpuinfomap := make(map[string]*ContainerCpuResourceInfo)
			for containername, containerresinfo := range podresinfo.ContainerInfoLists {
				containercpuinfo := &ContainerCpuResourceInfo{
					ContainerResourceInfo: ContainerResourceInfo[*ContainerCpuResourceInfo]{
						Request: containerresinfo.GetRequest(),
						Limit:   containerresinfo.GetLimit(),
						Usage:   containerresinfo.GetUsage(),
					},
				}
				containercpuinfomap[containername] = containercpuinfo

			}
			podcpuinfo.ContainerInfoLists = containercpuinfomap
			podcpuinfomap[podname] = podcpuinfo
		}
		wasteunitcpuinfo.PodResourceInfoLists = podcpuinfomap
		wastecpuinfounitlistsTyped[i] = *wasteunitcpuinfo
	}
	sort.Slice(wastecpuinfounitlistsTyped, func(i, j int) bool {
		return wastecpuinfounitlistsTyped[i].Wasted > wastecpuinfounitlistsTyped[j].Wasted
	})
	if filtered {
		return CpuByUnit{
			ResourceByUnit: ResourceByUnit[*ContainerCpuResourceInfo]{ // Use ResourceByUnit directly
				Filename:         byunitfilename,
				ResourceInfoList: wastecpuinfounitlistsTyped[:wastetopn],
			},
		}
	} else {
		return CpuByUnit{
			ResourceByUnit: ResourceByUnit[*ContainerCpuResourceInfo]{ // Use ResourceByUnit directly
				Filename:         byunitfilename,
				ResourceInfoList: wastecpuinfounitlistsTyped,
			},
		}
	}

	// cpubyunit := &CpuByUnit{
	// 	ResourceByUnit: ResourceByUnit[*ContainerCpuResourceInfo]{ // Use ResourceByUnit directly
	// 		Filename:         byunitfilename,
	// 		ResourceInfoList: wastecpuinfounitlistsTyped[:wastetopn],
	// 	},
	// }
	// return *cpubyunit
}

func GetWasteMemoryByUnit[T ResourceInfo](wasteresinfounitlists []UnitResourceInfo[T], byunitfilename string, wastetopn int, filtered bool) MemoryByUnit {
	wastememoryinfounitlistsTyped := make([]UnitResourceInfo[*ContainerMemoryResourceInfo], len(wasteresinfounitlists))
	for i, wasteunitresinfo := range wasteresinfounitlists {
		wasteunitmemoryinfo := &UnitResourceInfo[*ContainerMemoryResourceInfo]{
			WorkLoad: WorkLoad{
				Name:      wasteunitresinfo.Name,
				Type:      wasteunitresinfo.Type,
				Namespace: wasteunitresinfo.Namespace,
			},
			ContainerMaxResourceUsage: wasteunitresinfo.ContainerMaxResourceUsage,
			Wasted:                    wasteunitresinfo.Wasted,
		}
		podmemoryinfomap := make(map[string]PodResourceInfo[*ContainerMemoryResourceInfo])
		podmemoryinfo := PodResourceInfo[*ContainerMemoryResourceInfo]{}
		for podname, podresinfo := range wasteunitresinfo.PodResourceInfoLists {
			containermemoryinfomap := make(map[string]*ContainerMemoryResourceInfo)
			for containername, containerresinfo := range podresinfo.ContainerInfoLists {
				containermemoryinfo := &ContainerMemoryResourceInfo{
					ContainerResourceInfo: ContainerResourceInfo[*ContainerMemoryResourceInfo]{
						Request: containerresinfo.GetRequest(),
						Limit:   containerresinfo.GetLimit(),
						Usage:   containerresinfo.GetUsage(),
					},
				}
				containermemoryinfomap[containername] = containermemoryinfo

			}
			podmemoryinfo.ContainerInfoLists = containermemoryinfomap
			podmemoryinfomap[podname] = podmemoryinfo
		}
		wasteunitmemoryinfo.PodResourceInfoLists = podmemoryinfomap
		wastememoryinfounitlistsTyped[i] = *wasteunitmemoryinfo
	}

	sort.Slice(wastememoryinfounitlistsTyped, func(i, j int) bool {
		return wastememoryinfounitlistsTyped[i].Wasted > wastememoryinfounitlistsTyped[j].Wasted
	})
	if filtered {
		return MemoryByUnit{
			ResourceByUnit: ResourceByUnit[*ContainerMemoryResourceInfo]{
				Filename:         byunitfilename,
				ResourceInfoList: wastememoryinfounitlistsTyped[:wastetopn],
			},
		}
	} else {
		return MemoryByUnit{
			ResourceByUnit: ResourceByUnit[*ContainerMemoryResourceInfo]{
				Filename:         byunitfilename,
				ResourceInfoList: wastememoryinfounitlistsTyped,
			},
		}
	}

	// memorybyunit := &MemoryByUnit{
	// 	ResourceByUnit: ResourceByUnit[*ContainerMemoryResourceInfo]{
	// 		Filename:         byunitfilename,
	// 		ResourceInfoList: wastememoryinfounitlistsTyped[:wastetopn], // Use the entire list or adjust as needed
	// 	},
	// }
	// return *memorybyunit

}
