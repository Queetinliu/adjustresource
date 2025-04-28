package pkg

import (
	"context"
	"fmt"
	"slices"
	"k8s.io/api/apps/v1"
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

			// Process Deployments
			deployments, err := clientset.AppsV1().Deployments(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			deployMemoryInfoList, deployWasteInfoList, err := processWorkloadsMemory(v1api, clientset, nsegctx, deployments.Items, ns, "deployment")
			if err != nil {
				return err
			}
			
			
			deployMemoryInfoList, deployWasteInfoList, err = processWorkloadsMemory(v1api, clientset, nsegctx, deploymentInterfaces, ns, "deployment")
			if err != nil {
				return err
			}
			namespacememoryinfo.DeploymentMemoryInfoLists = deployMemoryInfoList
			wastememoryinfounitlists = append(wastememoryinfounitlists, deployWasteInfoList...)

			// Process StatefulSets
			statefulsets, err := clientset.AppsV1().StatefulSets(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			
			statefulsetMemoryInfoList, statefulsetWasteInfoList, err := processWorkloadsMemory(v1api, clientset, nsegctx, statefulsets, ns, "statefulset")
			if err != nil {
				return err
			}
			namespacememoryinfo.StateFulSetMemoryInfoLists = statefulsetMemoryInfoList
			wastememoryinfounitlists = append(wastememoryinfounitlists, statefulsetWasteInfoList...)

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

// processWorkloads processes a list of deployments or statefulsets
func processWorkloadsMemory(v1api v1.API, clientset *kubernetes.Clientset, ctx context.Context, workloads []v1.Deployment, ns string, workloadType string) ([]DeploymentMemoryInfo, []WasteMemoryInfoUnit, error) {
	var memoryInfoList []interface{}
	var wasteInfoList []WasteMemoryInfoUnit
	eg, egCtx := errgroup.WithContext(ctx)
	eg.SetLimit(concurrentlimit)
	mu := &sync.Mutex{}
	for _, workload := range workloads {
		workload := workload
		eg.Go(func() error {
			var name string
			
			name = workload.Name
			selector := fmt.Sprintf("app=%s", workload.Name)
			var singleMemoryInfo interface{}
			switch workloadType {
			case "deployment":
				singleMemoryInfo = &DeploymentMemoryInfo{DeploymentName: name}
			case "statefulset":
				singleMemoryInfo = &StateFulSetMemoryInfo{StateFulSetName: name}
			}


			pods, err := clientset.CoreV1().Pods(ns).List(egCtx, metav1.ListOptions{LabelSelector: selector})
			if err != nil {
				return err
			}
			// if there is no pod in the deployment, skip it
			if len(pods.Items) == 0 {
				log.Debug().Msgf("in namespace %s %s %s has no pod", ns, workloadType, name)
				return nil
			}
			podMemoryInfoLists, err := GetPodsMaxContainerMemoryUsage(v1api, clientset, ctx, pods, ns)
			if err != nil {
				return err
			}

			switch c := singleMemoryInfo.(type) {
			case *DeploymentMemoryInfo:
				c.podMemoryInfoLists = podMemoryInfoLists
			case *StateFulSetMemoryInfo:
				c.PodMemoryInfoLists = podMemoryInfoLists
			}

			for podname, podinfo := range podMemoryInfoLists {
				for containername, containerinfo := range podinfo.ContainerInfoLists {
					log.Debug().Msgf("in namespace %s %s %s pod %s container %s memory info is %+v", ns, workloadType, name, podname, containername, containerinfo)
					log.Debug().Msgf("in namespace %s %s %s pod %s waste memory is %f", ns, workloadType, name, podname, CalcuateMemoryWaste(containerinfo))
				}
			}
			for podname, podinfo := range podMemoryInfoLists {
				for containername, maxmemoryusage := range podinfo.ContainerMaxResourceUsage {
					log.Debug().Msgf("in namespace %s %s %s pod %s container %s the max memory usage is %f", ns, workloadType, name, podname, containername, maxmemoryusage)
				}
			}

			mu.Lock()
			if singleMemoryInfo == nil {
				return fmt.Errorf("singleMemoryInfo is nil")
			}
			memoryInfoList = append(memoryInfoList, singleMemoryInfo)
			wastememoryinfo := WasteMemoryInfoUnit{NamespaceName: ns, SubjectName: name, PodMemoryInfoLists: singleMemoryInfo.podMemoryInfoLists}
			wastememoryinfo.WastedMemory = CalcuateMemoryWasteByUnit(wastememoryinfo.PodMemoryInfoLists)
			wasteInfoList = append(wasteInfoList, wastememoryinfo)
			mu.Unlock()
			return nil
		})
	}
	err := eg.Wait()
	if err != nil {
		return nil, nil, err
	}
	return memoryInfoList, wasteInfoList, nil
}
