package pkg

import (
	"context"
	"flag"
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"sync"

	"github.com/prometheus/client_golang/api"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"golang.org/x/sync/errgroup"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/util/homedir"
)

const (
	dce4vm_prometheus_url   = "http://30.1.64.244:30072"
	dce4qc_prometheus_url   = "http://10.1.77.244:30072"
	dce4prod_prometheus_url = "http://10.2.67.244:30072"
)

var clusterctxprometheusmap = make(map[string]string)

func init() {
	clusterctxprometheusmap["dce4-vm"] = dce4vm_prometheus_url
	clusterctxprometheusmap["dce4-qc"] = dce4qc_prometheus_url
	clusterctxprometheusmap["dce4-prod"] = dce4prod_prometheus_url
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

	// write the result to a file
	err = CreateExcelByNameSpace(namespacecpuinfolist[:10])
	if err != nil {
		return err
	}
	sort.Slice(wastecpuinfounitlists, func(i, j int) bool {
		return wastecpuinfounitlists[i].WastedCpu > wastecpuinfounitlists[j].WastedCpu
	})

	//for _, namespacecpuinfo := range namespacecpuinfolist {
	//	log.Debug().Msgf("namespace %s cpu info is %+v", namespacecpuinfo.NamespaceName, namespacecpuinfo)
	//}
	err = WriteExcelByUnit(wastecpuinfounitlists[:50])
	if err != nil {
		return err
	}
	return nil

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

func Querycpu(clientset *kubernetes.Clientset, clusterctx string, namespaces []string) ([]NamespaceCpuInfo, []WasteCpuInfoUnit, error) {
	ctx := context.Background()
	v1api, err := GetPrometheusAPi(clusterctx)
	if err != nil {
		return []NamespaceCpuInfo{}, []WasteCpuInfoUnit{}, err
	}
	var namespacecpuinfolist []NamespaceCpuInfo
	wastecpuinfounitlists := make([]WasteCpuInfoUnit, 0)
	nseg, nsegctx := errgroup.WithContext(ctx)
	nseg.SetLimit(concurrentlimit)
	nsmu := &sync.Mutex{}
	for _, ns := range namespaces {
		ns := ns
		nseg.Go(func() error {
			// exclude some namespaces
			if slices.Contains(excludenamespaces, ns) {
				return nil
			}
			var namespacecpuinfo NamespaceCpuInfo
			namespacecpuinfo.NamespaceName = ns
			// get deployments in namespace
			deployments, err := clientset.AppsV1().Deployments(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			//var deploymentcpumaxusage = make(map[string]map[string]ContainerCpuResourceInfo)
			var deploycpuinfolist []DeploymentCpuInfo
			deployeg, deployegctx := errgroup.WithContext(nsegctx)
			deployeg.SetLimit(concurrentlimit)
			deploymu := &sync.Mutex{}

			for _, deployment := range deployments.Items {
				deployment := deployment
				deployeg.Go(func() error {
					var deploycpuinfo DeploymentCpuInfo
					deploycpuinfo.DeploymentName = deployment.Name
					//var containercpuinfomap = make(map[string]ContainerCpuResourceInfo)
					pods, err := clientset.CoreV1().Pods(ns).List(deployegctx, metav1.ListOptions{LabelSelector: fmt.Sprintf("app=%s", deployment.Name)})
					if err != nil {
						return err
					}
					// if there is no pod in the deployment, skip it
					if len(pods.Items) == 0 {
						log.Debug().Msgf("in namespace %s deployment %s has no pod", ns, deployment.Name)
						return nil
					}
					//deploycpuinfo.PodsNumber = len(pods.Items)
					podcpuinfomap, err := GetPodsMaxContainerCpuUsage(v1api, clientset, ctx, pods, ns)
					if err != nil {
						return err
					}
					deploycpuinfo.podCpuInfoLists = podcpuinfomap
					/*
						for name, maxcpuusage := range containermaxcpuusagemap {
							//log.Debug().Msgf("deployment %s container %s max cpu usage is %f", deployment.Name, containercpulist.ContainerName, containercpulist.MaxCpuUsage)
							containercpuinfomap[name] = ContainerCpuResourceInfo{
								MaxCpuUsage: maxcpuusage,
							}

						}

						containercpureqlimitmap, err := GetDeploymentContainerCpuRequestAndLimit(clientset, deployment, ns)
						if err != nil {
							return err
						}

						for name, cpureqlimit := range containercpureqlimitmap {
							containercpuinfomap[name] = ContainerCpuResourceInfo{
								RequestCpu:  cpureqlimit.RequestCpu,
								LimitCpu:    cpureqlimit.LimitCpu,
								MaxCpuUsage: containercpuinfomap[name].MaxCpuUsage,
							}
						}

						deploycpuinfo.ContainerCpuInfoLists = containercpuinfomap

						for name, cpuinfo := range deploycpuinfo.ContainerCpuInfoLists {

							log.Debug().Msgf("in namespace %s deployment %s container %s cpu info is %+v", ns, deploycpuinfo.DeploymentName, name, cpuinfo)
							log.Debug().Msgf("in namespace %s deployment %s waste cpu is %f", ns, deploycpuinfo.DeploymentName, CalcuateCpuWaste(cpuinfo))
							log.Debug().Msgf("in namespace %s deployment %s container %s suggested cpu is %s", ns, deploycpuinfo.DeploymentName, name, GetSuggestedCpuRequest(cpuinfo))
						}
					*/

					deploymentname := deploycpuinfo.DeploymentName
					for podname, podinfo := range deploycpuinfo.podCpuInfoLists {
						for containername, containerinfo := range podinfo.ContainerCpuInfoLists {
							log.Debug().Msgf("in namespace %s deployment %s pod %s container %s cpu info is %+v", ns, deploymentname, podname, containername, containerinfo)
							log.Debug().Msgf("in namespace %s deployment %s pod %s waste cpu is %f", ns, deploymentname, podname, CalcuateCpuWaste(containerinfo))
						}
					}
					for podname, podinfo := range deploycpuinfo.podCpuInfoLists {
						for containername, maxcpuusage := range podinfo.ContainerMaxCpuUsageMap {
							log.Debug().Msgf("in namespace %s deployment %s pod %s container %s the max cpu usage is %f", ns, deploymentname, podname, containername, maxcpuusage)
						}
					}

					deploymu.Lock()
					deploycpuinfolist = append(deploycpuinfolist, deploycpuinfo)
					wastecpuinfo := WasteCpuInfoUnit{NamespaceName: ns, SubjectName: deployment.Name, PodCpuInfoLists: deploycpuinfo.podCpuInfoLists}
					wastecpuinfo.WastedCpu = CalcuateCpuWasteByUnit(wastecpuinfo)
					wastecpuinfounitlists = append(wastecpuinfounitlists, wastecpuinfo)
					deploymu.Unlock()
					return nil
				})

			}
			err = deployeg.Wait()
			if err != nil {
				return err
			}
			// get statefulsets in namespace
			statefulsets, err := clientset.AppsV1().StatefulSets(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			var statefulsetcpuinfolist []StateFulSetCpuInfo
			statefulseteg, statefulsetegctx := errgroup.WithContext(nsegctx)
			statefulseteg.SetLimit(concurrentlimit)
			statefulmu := &sync.Mutex{}
			for _, statefulset := range statefulsets.Items {
				statefulset := statefulset
				statefulseteg.Go(func() error {
					var statefulsetcpuinfo StateFulSetCpuInfo
					statefulsetcpuinfo.StateFulSetName = statefulset.Name
					//var containercpuinfomap = make(map[string]ContainerCpuResourceInfo)
					pods, err := clientset.CoreV1().Pods(ns).List(statefulsetegctx, metav1.ListOptions{LabelSelector: fmt.Sprintf("app=%s", statefulset.Name)})
					if err != nil {
						return err
					}
					// if there is no pod in the deployment, skip it
					if len(pods.Items) == 0 {
						log.Debug().Msgf("in namespace %s statefulset %s has no pod", ns, statefulset.Name)
						return nil
					}
					//statefulsetcpuinfo.PodsNumber = len(pods.Items)
					podcpuinfomap, err := GetPodsMaxContainerCpuUsage(v1api, clientset, ctx, pods, ns)
					if err != nil {
						return err
					}
					statefulsetcpuinfo.PodCpuInfoLists = podcpuinfomap
					/*
						for name, maxcpuusage := range containermaxcpuusagemap {
							//log.Debug().Msgf("deployment %s container %s max cpu usage is %f", deployment.Name, containercpulist.ContainerName, containercpulist.MaxCpuUsage)
							containercpuinfomap[name] = ContainerCpuResourceInfo{
								MaxCpuUsage: maxcpuusage,
							}

						}

						containercpureqlimitmap, err := GetStatefulSetContainerCpuRequestAndLimit(clientset, statefulset, ns)
						if err != nil {
							return err
						}
						for name, cpureqlimit := range containercpureqlimitmap {
							containercpuinfomap[name] = ContainerCpuResourceInfo{
								RequestCpu:  cpureqlimit.RequestCpu,
								LimitCpu:    cpureqlimit.LimitCpu,
								MaxCpuUsage: containercpuinfomap[name].MaxCpuUsage,
							}
						}

						statefulsetcpuinfo.ContainerCpuInfoLists = containercpuinfomap
						for name, cpuinfo := range statefulsetcpuinfo.ContainerCpuInfoLists {
							log.Debug().Msgf("in namespace %s statefulset %s container %s cpu info is %+v", ns, statefulsetcpuinfo.StateFulSetName, name, cpuinfo)
							log.Debug().Msgf("in namespace %s statefulset %s waste cpu is %f", ns, statefulsetcpuinfo.StateFulSetName, CalcuateCpuWaste(cpuinfo))
						}*/
					statefulsetname := statefulsetcpuinfo.StateFulSetName
					for podname, podinfo := range statefulsetcpuinfo.PodCpuInfoLists {
						for containername, containerinfo := range podinfo.ContainerCpuInfoLists {
							log.Debug().Msgf("in namespace %s deployment %s pod %s container %s cpu info is %+v", ns, statefulsetname, podname, containername, containerinfo)
							log.Debug().Msgf("in namespace %s deployment %s pod %s waste cpu is %f", ns, statefulsetname, podname, CalcuateCpuWaste(containerinfo))
						}
					}
					for podname, podinfo := range statefulsetcpuinfo.PodCpuInfoLists {
						for containername, maxcpuusage := range podinfo.ContainerMaxCpuUsageMap {
							log.Debug().Msgf("in namespace %s deployment %s pod %s container %s the max cpu usage is %f", ns, statefulsetname, podname, containername, maxcpuusage)
						}
					}
					statefulmu.Lock()
					statefulsetcpuinfolist = append(statefulsetcpuinfolist, statefulsetcpuinfo)
					wastecpuinfo := WasteCpuInfoUnit{NamespaceName: ns, SubjectName: statefulset.Name, PodCpuInfoLists: statefulsetcpuinfo.PodCpuInfoLists}
					wastecpuinfo.WastedCpu = CalcuateCpuWasteByUnit(wastecpuinfo)
					wastecpuinfounitlists = append(wastecpuinfounitlists, wastecpuinfo)
					statefulmu.Unlock()
					return nil
				})

			}
			err = statefulseteg.Wait()
			if err != nil {
				return err
			}
			namespacecpuinfo.DeploymentCpuInfoLists = deploycpuinfolist
			namespacecpuinfo.StateFulSetCpuInfoLists = statefulsetcpuinfolist
			namespacecpuinfo.WastedCpu = CalcuateCpuWasteByNamespce(namespacecpuinfo)
			nsmu.Lock()
			namespacecpuinfolist = append(namespacecpuinfolist, namespacecpuinfo)
			nsmu.Unlock()
			return nil
		})

	}
	err = nseg.Wait()
	if err != nil {
		return []NamespaceCpuInfo{}, []WasteCpuInfoUnit{}, err
	}
	return namespacecpuinfolist, wastecpuinfounitlists, nil
}

func GetPrometheusAPi(clusterctx string) (v1.API, error) {
	promClient, err := api.NewClient(api.Config{
		Address: clusterctxprometheusmap[clusterctx],
	})
	if err != nil {
		return nil, err
	}
	return v1.NewAPI(promClient), nil

}
