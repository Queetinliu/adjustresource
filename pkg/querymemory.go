package pkg

import (
	"context"
	"fmt"
	"slices"
	"sync"

	
	"github.com/rs/zerolog/log"
	"golang.org/x/sync/errgroup"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)


func QueryMemory(clientset *kubernetes.Clientset, clusterctx string, namespaces []string) ([]NamespaceMemoryInfo, []WasteMemoryInfoUnit, error) {
	ctx := context.Background()
	v1api, err := GetPrometheusAPi(clusterctx)
	if err != nil {
		return []NamespaceMemoryInfo{}, []WasteMemoryInfoUnit{}, err
	}
	var namespacememoryinfolist []NamespaceMemoryInfo
	wastememoryinfounitlists := make([]WasteMemoryInfoUnit, 0)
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
			var namespacememoryinfo NamespaceMemoryInfo
			namespacememoryinfo.NamespaceName = ns
			// get deployments in namespace
			deployments, err := clientset.AppsV1().Deployments(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
		
			var deploymemoryinfolist []DeploymentMemoryInfo
			deployeg, deployegctx := errgroup.WithContext(nsegctx)
			deployeg.SetLimit(concurrentlimit)
			deploymu := &sync.Mutex{}

			for _, deployment := range deployments.Items {
				deployment := deployment
				deployeg.Go(func() error {
					var deploymemoryinfo DeploymentMemoryInfo
					deploymemoryinfo.DeploymentName = deployment.Name
					pods, err := clientset.CoreV1().Pods(ns).List(deployegctx, metav1.ListOptions{LabelSelector: fmt.Sprintf("app=%s", deployment.Name)})
					if err != nil {
						return err
					}
					// if there is no pod in the deployment, skip it
					if len(pods.Items) == 0 {
						log.Debug().Msgf("in namespace %s deployment %s has no pod", ns, deployment.Name)
						return nil
					}
					podmemoryinfomap, err := GetPodsMaxContainerMemoryUsage(v1api, clientset, ctx, pods, ns)
					if err != nil {
						return err
					}
					//log.Debug().Msgf("pod memory info is %+v", podmemoryinfomap)
					deploymemoryinfo.podMemoryInfoLists = podmemoryinfomap

					deploymentname := deploymemoryinfo.DeploymentName
					for podname, podinfo := range deploymemoryinfo.podMemoryInfoLists {
						for containername, containerinfo := range podinfo.ContainerMemoryInfoLists {
							log.Debug().Msgf("in namespace %s deployment %s pod %s container %s memory info is %+v", ns, deploymentname, podname, containername, containerinfo)
							log.Debug().Msgf("in namespace %s deployment %s pod %s waste memory is %f", ns, deploymentname, podname, CalcuateMemoryWaste(containerinfo))
						}
					}
					for podname, podinfo := range deploymemoryinfo.podMemoryInfoLists {
						for containername, maxmemoryusage := range podinfo.ContainerMaxMemoryUsageMap {
							log.Debug().Msgf("in namespace %s deployment %s pod %s container %s the max memory usage is %f", ns, deploymentname, podname, containername, maxmemoryusage)
						}
					}

					deploymu.Lock()
					deploymemoryinfolist = append(deploymemoryinfolist, deploymemoryinfo)
					wastememoryinfo := WasteMemoryInfoUnit{NamespaceName: ns, SubjectName: deployment.Name, PodMemoryInfoLists: deploymemoryinfo.podMemoryInfoLists}
					wastememoryinfo.WastedMemory = CalcuateMemoryWasteByUnit(wastememoryinfo.PodMemoryInfoLists)
					wastememoryinfounitlists = append(wastememoryinfounitlists, wastememoryinfo)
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
			var statefulsetmemoryinfolist []StateFulSetMemoryInfo
			statefulseteg, statefulsetegctx := errgroup.WithContext(nsegctx)
			statefulseteg.SetLimit(concurrentlimit)
			statefulmu := &sync.Mutex{}
			for _, statefulset := range statefulsets.Items {
				statefulset := statefulset
				statefulseteg.Go(func() error {
					var statefulsetmemoryinfo StateFulSetMemoryInfo
					statefulsetmemoryinfo.StateFulSetName = statefulset.Name
					pods, err := clientset.CoreV1().Pods(ns).List(statefulsetegctx, metav1.ListOptions{LabelSelector: fmt.Sprintf("app=%s", statefulset.Name)})
					if err != nil {
						return err
					}
					// if there is no pod in the deployment, skip it
					if len(pods.Items) == 0 {
						log.Debug().Msgf("in namespace %s statefulset %s has no pod", ns, statefulset.Name)
						return nil
					}
					podmemoryinfomap, err := GetPodsMaxContainerMemoryUsage(v1api, clientset, ctx, pods, ns)
					if err != nil {
						return err
					}
					statefulsetmemoryinfo.PodMemoryInfoLists = podmemoryinfomap

					statefulsetname := statefulsetmemoryinfo.StateFulSetName
					for podname, podinfo := range statefulsetmemoryinfo.PodMemoryInfoLists {
						for containername, containerinfo := range podinfo.ContainerMemoryInfoLists {
							log.Debug().Msgf("in namespace %s deployment %s pod %s container %s memory info is %+v", ns, statefulsetname, podname, containername, containerinfo)
							log.Debug().Msgf("in namespace %s deployment %s pod %s waste memory is %f", ns, statefulsetname, podname, CalcuateMemoryWaste(containerinfo))
						}
					}
					for podname, podinfo := range statefulsetmemoryinfo.PodMemoryInfoLists {
						for containername, maxmemoryusage := range podinfo.ContainerMaxMemoryUsageMap {
							log.Debug().Msgf("in namespace %s deployment %s pod %s container %s the max memory usage is %f", ns, statefulsetname, podname, containername, maxmemoryusage)
						}
					}
					statefulmu.Lock()
					statefulsetmemoryinfolist = append(statefulsetmemoryinfolist, statefulsetmemoryinfo)
					wastememoryinfo := WasteMemoryInfoUnit{NamespaceName: ns, SubjectName: statefulset.Name, PodMemoryInfoLists: statefulsetmemoryinfo.PodMemoryInfoLists}
					wastememoryinfo.WastedMemory = CalcuateMemoryWasteByUnit(wastememoryinfo.PodMemoryInfoLists)
					wastememoryinfounitlists = append(wastememoryinfounitlists, wastememoryinfo)
					statefulmu.Unlock()
					return nil
				})

			}
			err = statefulseteg.Wait()
			if err != nil {
				return err
			}
			namespacememoryinfo.DeploymentMemoryInfoLists = deploymemoryinfolist
			namespacememoryinfo.StateFulSetMemoryInfoLists = statefulsetmemoryinfolist
			namespacememoryinfo.WastedMemory = CalcuateMemoryWasteByNamespce(namespacememoryinfo)
			nsmu.Lock()
			namespacememoryinfolist = append(namespacememoryinfolist, namespacememoryinfo)
			nsmu.Unlock()
			return nil
		})

	}
	err = nseg.Wait()
	if err != nil {
		return []NamespaceMemoryInfo{}, []WasteMemoryInfoUnit{}, err
	}
	return namespacememoryinfolist, wastememoryinfounitlists, nil
}