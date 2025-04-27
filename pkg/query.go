package pkg

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/prometheus/client_golang/api"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/rs/zerolog/log"
	"golang.org/x/sync/errgroup"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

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
					wastecpuinfo.WastedCpu = CalcuateCpuWasteByUnit(wastecpuinfo.PodCpuInfoLists)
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
					wastecpuinfo.WastedCpu = CalcuateCpuWasteByUnit(wastecpuinfo.PodCpuInfoLists)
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
