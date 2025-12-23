package pkg

import (
	"flag"
	"fmt"
	"path/filepath"
	"sort"
	"time"

	"github.com/rs/zerolog"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/util/homedir"
)

const (
	dce4vm_prometheus_url   = "http://30.1.64.244:30072"
	dce4qc_prometheus_url   = "http://10.1.77.249:30072"
	dce4prod_prometheus_url = "http://10.2.67.244:30072"
	//dce4dr_prometheus_url   = "http://30.2.67.244:30072"
	tcs_prometheus_url      = "infrastore.yunapi3.tcs.tcstest.z-bank.com"

	WasteUnitTopN = 9
)

var clusterctxprometheusmap = make(map[string]string)

func init() {
	clusterctxprometheusmap["dce4-vm"] = dce4vm_prometheus_url
	clusterctxprometheusmap["dce4-qc"] = dce4qc_prometheus_url
	clusterctxprometheusmap["dce4-prod"] = dce4prod_prometheus_url
	clusterctxprometheusmap["dce4-dr"] = dce4prod_prometheus_url
	clusterctxprometheusmap["tcs"] = tcs_prometheus_url
}

var excludenamespaces = []string{"dce-system", "demo", "devops", "dx-insight", "kube-system"}

func QueryAndWrite() error {
	// use flag to get namespace name and cluster name
	zerolog.SetGlobalLevel(zerolog.DebugLevel)
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	clusterctx := flag.String("c", "dce4-prod", "specific the cluster name,can only be one of dce4-vm,dce4-qc,dce4-prod,dce4-dr")
	reporttype := flag.String("t", "cpu", "specific the type of resource to report,can only be cpu or memory")

	//如果Kubeconfig放在别处定义，会出现flag.Parse()出现在参数定义之前，会出现各种问题。
	var kubeconfig *string
	if home := homedir.HomeDir(); home != "" {
		kubeconfig = flag.String("kubeconfig", filepath.Join(home, ".kube", "allclusters.kubeconfig"), "(optional) absolute path to the kubeconfig file")
	} else {
		kubeconfig = flag.String("kubeconfig", "", "absolute path to the kubeconfig file")
	}
	flag.Parse()

	clientset, err := GetClientSet(*clusterctx, *kubeconfig)
	if err != nil {
		return err
	}
	namespaces, err := GetNamespaces(clientset)
	if err != nil {
		return err
	}
	switch *reporttype {
	case "cpu":
		err = GetResourceWaste[*ContainerCpuResourceInfo](clientset, clusterctx, namespaces, "cpu")
		if err != nil {
			return err
		}
	case "memory":
		err = GetResourceWaste[*ContainerMemoryResourceInfo](clientset, clusterctx, namespaces, "memory")
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("the report type is not supported,only cpu and memory are supported")
	}
	return nil

}

func GetResourceWaste[T ResourceInfo](clientset *kubernetes.Clientset, clusterctx *string, namespaces []string, resourcetype string) error {
	 wasteresinfounitlists, err := QueryResouce[T](clientset, *clusterctx, namespaces, resourcetype)
	if err != nil {
		return err
	}
	//namespaceresinfolist = SortByNamespaceResourceWaste(namespaceresinfolist)
	// get time with format YYYYMMDDHHMMSS
	currcenttime := time.Now().Format("20060102150405")
	// save the excel file
	// get the resourceinfo type
	switch resourcetype {
	case "cpu":
		//bynamespacefilename := fmt.Sprintf("%s-%s-%s-bynamespace.xlsx", *clusterctx, currcenttime, resourcetype)
		byunitfilename := fmt.Sprintf("%s-%s-%s-byunit.xlsx", *clusterctx, currcenttime, resourcetype)
		//namespacecpuinfolist := make([]NamespaceResourceInfo[*ContainerCpuResourceInfo], len(namespaceresinfolist))
		// for i, namespaceresinfo := range namespaceresinfolist {
		// 	namespacecpuinfo := &NamespaceResourceInfo[*ContainerCpuResourceInfo]{
		// 		NamespaceName: namespaceresinfo.NamespaceName,
		// 	}
		// 	unitcpuinfolist := UnitResourceInfo[*ContainerCpuResourceInfo]{}
		// 	unitcpuinfomap := make(map[string]UnitResourceInfo[*ContainerCpuResourceInfo])

		// 	for unitname, unitresinfolist := range namespaceresinfo.UnitResourceInfoLists {
		// 		unitcpuinfolist.WorkLoad = WorkLoad{
		// 			Name:      unitresinfolist.Name,
		// 			Type:      unitresinfolist.Type,
		// 			Namespace: unitresinfolist.Namespace,
		// 		}
		// 		unitcpuinfolist.ContainerMaxResourceUsage = unitresinfolist.ContainerMaxResourceUsage
		// 		unitcpuinfolist.Wasted = unitresinfolist.Wasted

		// 		podcpuinfomap := make(map[string]PodResourceInfo[*ContainerCpuResourceInfo])
		// 		podcpuinfo := PodResourceInfo[*ContainerCpuResourceInfo]{}
		// 		for podname, podresinfo := range unitresinfolist.PodResourceInfoLists {
		// 			containerresmap := make(map[string]*ContainerCpuResourceInfo)
		// 			for containername, containerinfo := range podresinfo.ContainerInfoLists {
		// 				// convert containerinfo to containercpuinfo
		// 				containercpuinfo := &ContainerCpuResourceInfo{
		// 					ContainerResourceInfo: ContainerResourceInfo[*ContainerCpuResourceInfo]{
		// 						Request: containerinfo.GetRequest(),
		// 						Limit:   containerinfo.GetLimit(),
		// 						Usage:   containerinfo.GetUsage(),
		// 					},
		// 				}
		// 				containerresmap[containername] = containercpuinfo
		// 			}
		// 			podcpuinfo.ContainerInfoLists = containerresmap
		// 			podcpuinfomap[podname] = podcpuinfo
		// 		}

		// 		unitcpuinfolist.PodResourceInfoLists = podcpuinfomap
		// 		unitcpuinfomap[unitname] = unitcpuinfolist
		// 	}
		// 	namespacecpuinfo.UnitResourceInfoLists = unitcpuinfomap
		// 	namespacecpuinfolist[i] = *namespacecpuinfo
		// }
		// cpubyname := &CpuByNameSpace{ResourceByNameSpace: ResourceByNameSpace[*ContainerCpuResourceInfo]{
		// 	Filename:         bynamespacefilename,
		// 	ResourceInfoList: namespacecpuinfolist[:10],
		// }}
		// err = cpubyname.WriteExcel()
		// if err != nil {
		// 	return fmt.Errorf("error writing CPU by namespace Excel: %w", err)
		// }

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
		cpubyunit := &CpuByUnit{
			ResourceByUnit: ResourceByUnit[*ContainerCpuResourceInfo]{ // Use ResourceByUnit directly
				Filename:         byunitfilename,
				ResourceInfoList: wastecpuinfounitlistsTyped[:WasteUnitTopN],
			},
		}
		err = cpubyunit.WriteExcel()
		if err != nil {
			return fmt.Errorf("error writing CPU by unit Excel: %w", err)
		}

		return nil
	case "memory":
		//bynamespacefilename := fmt.Sprintf("%s-%s-%s-bynamespace.xlsx", *clusterctx, currcenttime, resourcetype)
		byunitfilename := fmt.Sprintf("%s-%s-%s-byunit.xlsx", *clusterctx, currcenttime, resourcetype)
		// namespacememoryinfolist := make([]NamespaceResourceInfo[*ContainerMemoryResourceInfo], len(namespaceresinfolist))
		// for i, namespaceresinfo := range namespaceresinfolist {
		// 	namespacememoryinfo := &NamespaceResourceInfo[*ContainerMemoryResourceInfo]{
		// 		NamespaceName: namespaceresinfo.NamespaceName,
		// 	}
		// 	unitmemoryinfolist := UnitResourceInfo[*ContainerMemoryResourceInfo]{}
		// 	unitmemoryinfomap := make(map[string]UnitResourceInfo[*ContainerMemoryResourceInfo])

		// 	for unitname, unitresinfolist := range namespaceresinfo.UnitResourceInfoLists {
		// 		unitmemoryinfolist.WorkLoad = WorkLoad{
		// 			Name:      unitresinfolist.Name,
		// 			Type:      unitresinfolist.Type,
		// 			Namespace: unitresinfolist.Namespace,
		// 		}

		// 		unitmemoryinfolist.ContainerMaxResourceUsage = unitresinfolist.ContainerMaxResourceUsage
		// 		unitmemoryinfolist.Wasted = unitresinfolist.Wasted

		// 		podmemoryinfomap := make(map[string]PodResourceInfo[*ContainerMemoryResourceInfo])
		// 		podmemoryinfo := PodResourceInfo[*ContainerMemoryResourceInfo]{}
		// 		for podname, podresinfo := range unitresinfolist.PodResourceInfoLists {
		// 			containerresmap := make(map[string]*ContainerMemoryResourceInfo)
		// 			for containername, containerinfo := range podresinfo.ContainerInfoLists {
		// 				// convert containerinfo to containercpuinfo
		// 				containermemoryinfo := &ContainerMemoryResourceInfo{
		// 					ContainerResourceInfo: ContainerResourceInfo[*ContainerMemoryResourceInfo]{
		// 						Request: containerinfo.GetRequest(),
		// 						Limit:   containerinfo.GetLimit(),
		// 						Usage:   containerinfo.GetUsage(),
		// 					},
		// 				}
		// 				containerresmap[containername] = containermemoryinfo
		// 			}
		// 			podmemoryinfo.ContainerInfoLists = containerresmap
		// 			podmemoryinfomap[podname] = podmemoryinfo
		// 		}

		// 		unitmemoryinfolist.PodResourceInfoLists = podmemoryinfomap
		// 		unitmemoryinfomap[unitname] = unitmemoryinfolist
		// 	}

		// 	namespacememoryinfo.UnitResourceInfoLists = unitmemoryinfomap
		// 	namespacememoryinfolist[i] = *namespacememoryinfo
		// }
		// memorybynamespace := &MemoryByNameSpace{
		// 	ResourceByNameSpace: ResourceByNameSpace[*ContainerMemoryResourceInfo]{
		// 		Filename:         bynamespacefilename,
		// 		ResourceInfoList: namespacememoryinfolist[:10],
		// 	}}

		// err = memorybynamespace.WriteExcel()
		// if err != nil {
		// 	return err
		// }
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

		memorybyunit := &MemoryByUnit{
			ResourceByUnit: ResourceByUnit[*ContainerMemoryResourceInfo]{
				Filename:         byunitfilename,
				ResourceInfoList: wastememoryinfounitlistsTyped[:WasteUnitTopN], // Use the entire list or adjust as needed
			},
		}
		err = memorybyunit.WriteExcel()
		if err != nil {
			return err
		}
		return nil
	default:
		return fmt.Errorf("the resource type is not supported")
	}
}
