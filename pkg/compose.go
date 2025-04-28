package pkg

import (
	"flag"
	"fmt"
	"path/filepath"
	"sort"
	"time"

	"github.com/rs/zerolog"
	"k8s.io/client-go/util/homedir"
)

const (
	dce4vm_prometheus_url   = "http://30.1.64.244:30072"
	dce4qc_prometheus_url   = "http://10.1.77.244:30072"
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
