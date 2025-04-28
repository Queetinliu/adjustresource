package pkg

import (
	"flag"
	"fmt"
	"path/filepath"
	"sort"
	"time"

	"github.com/rs/zerolog"
	"k8s.io/client-go/util/homedir"
	"k8s.io/client-go/kubernetes"
)

const (
	dce4vm_prometheus_url   = "http://30.1.64.244:30072"
	dce4qc_prometheus_url   = "http://10.1.77.249:30072"
	dce4prod_prometheus_url = "http://10.2.67.244:30072"
	dce4dr_prometheus_url   = "http://30.2.67.244:30072"
)

var clusterctxprometheusmap = make(map[string]string)

func init() {
	clusterctxprometheusmap["dce4-vm"] = dce4vm_prometheus_url
	clusterctxprometheusmap["dce4-qc"] = dce4qc_prometheus_url
	clusterctxprometheusmap["dce4-prod"] = dce4prod_prometheus_url
	clusterctxprometheusmap["dce4-dr"] = dce4prod_prometheus_url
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
		kubeconfig = flag.String("kubeconfig", filepath.Join(home, ".kube", "allcluster.kubeconfig"), "(optional) absolute path to the kubeconfig file")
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
	if *reporttype == "cpu" {
		err = GetCpuWaste(clientset, clusterctx, namespaces)
		if err != nil {
			return err
		}
	} else if *reporttype == "memory" {
		err = GetMemoryWaste(clientset, clusterctx, namespaces)
		if err != nil {
			return err
		}
	} else {
		return fmt.Errorf("the report type is not supported,only cpu and memory are supported")
	}
	return nil

	/*
		// write the result to a file
		err = CreateExcelByNameSpace(namespacecpuinfolist[:10])
		if err != nil {
			return err
		}


		err = WriteExcelByUnit(wastecpuinfounitlists[:50])
		if err != nil {
			return err
		}
		return nil
	*/

}

func GetCpuWaste(clientset *kubernetes.Clientset, clusterctx *string, namespaces []string) error {
	namespacecpuinfolist, wastecpuinfounitlists, err := Querycpu(clientset, *clusterctx, namespaces)
	if err != nil {
		return err
	}
	// sort the namespacecpuinfolist by cpu waste
	namespacecpuinfolist = SortByNamespaceCpuWaste(namespacecpuinfolist)

	// get time with format YYYYMMDDHHMMSS
	currcenttime := time.Now().Format("20060102150405")
	// save the excel file
	bynamespacefilename := fmt.Sprintf("%s-cpubynamespace.xlsx", currcenttime)
	byunitfilename := fmt.Sprintf("%s-cpubyunit.xlsx", currcenttime)

	var cpubynamespace WriteExceler = &CpuByNameSpace{
		Filename:    bynamespacefilename,
		CpuInfoList: namespacecpuinfolist[:10],
	}
	err = cpubynamespace.WriteExcel()
	if err != nil {
		return err
	}
	sort.Slice(wastecpuinfounitlists, func(i, j int) bool {
		return wastecpuinfounitlists[i].WastedCpu > wastecpuinfounitlists[j].WastedCpu
	})

	var cpubyunit WriteExceler = &CpuByUnit{
		Filename:    byunitfilename,
		CpuInfoList: wastecpuinfounitlists[:50],
	}
	err = cpubyunit.WriteExcel()
	if err != nil {
		return err
	}
	return nil
}

func GetMemoryWaste(clientset *kubernetes.Clientset, clusterctx *string, namespaces []string) error {
	namespacememoryinfolist, wastememoryinfounitlists, err := QueryMemory(clientset, *clusterctx, namespaces)
	if err != nil {
		return err
	}
	// sort the namespacememoryinfolist by memory waste
	namespacememoryinfolist = SortByNamespaceMemoryWaste(namespacememoryinfolist)
	// get time with format YYYYMMDDHHMMSS
	currcenttime := time.Now().Format("20060102150405")
	// save the excel file
	bynamespacefilename := fmt.Sprintf("%s-memorybynamespace.xlsx", currcenttime)
	byunitfilename := fmt.Sprintf("%s-memorybyunit.xlsx", currcenttime)
	var memorybynamespace WriteExceler = &MemoryByNameSpace{
		Filename:    bynamespacefilename,
		MemoryInfoList: namespacememoryinfolist[:10],
	}
	err = memorybynamespace.WriteExcel()
	if err!= nil {
		return err
	}
	sort.Slice(wastememoryinfounitlists, func(i, j int) bool {
		return wastememoryinfounitlists[i].WastedMemory > wastememoryinfounitlists[j].WastedMemory
	})
	var memorybyunit WriteExceler = &MemoryByUnit{
		Filename:    byunitfilename,
		MemoryInfoList: wastememoryinfounitlists[:50],
	}
	err = memorybyunit.WriteExcel()
	if err != nil {
		return err
	}
	return nil

}