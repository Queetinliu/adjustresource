package pkg

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/rs/zerolog/log"
	"golang.org/x/sync/errgroup"
	k8sv1 "k8s.io/api/apps/v1"
	"reflect"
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
			deploymentsInterface := make([]interface{}, len(deployments.Items))
			for i, item := range deployments.Items {
				deploymentsInterface[i] = item
			}

			deployMemoryInfoList, deployWasteInfoList, err := processWorkloadsMemory(v1api, clientset, nsegctx, deploymentsInterface, ns, "deployment")
			if err != nil {
				return err
			}

			deployMemoryInfoListTyped := make([]DeploymentMemoryInfo, len(deployMemoryInfoList))
			for i, item := range deployMemoryInfoList {
				typedItem, ok := item.(*DeploymentMemoryInfo)
				if !ok {
					return fmt.Errorf("unexpected type in deployMemoryInfoList, type is %s", reflect.TypeOf(item))
				}
				deployMemoryInfoListTyped[i] = *typedItem
			}
			namespacememoryinfo.DeploymentMemoryInfoLists = deployMemoryInfoListTyped
			wastememoryinfounitlists = append(wastememoryinfounitlists, deployWasteInfoList...)

			// Process StatefulSets
			statefulsets, err := clientset.AppsV1().StatefulSets(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			statefulsetsInterface := make([]interface{}, len(statefulsets.Items))
			for i, item := range statefulsets.Items {
				statefulsetsInterface[i] = item
			}

			statefulsetMemoryInfoList, statefulsetWasteInfoList, err := processWorkloadsMemory(v1api, clientset, nsegctx, statefulsetsInterface, ns, "statefulset")
			if err != nil {
				return err
			}
			statefulsetMemoryInfoListTyped := make([]StateFulSetMemoryInfo, len(statefulsetMemoryInfoList))
			for i, item := range statefulsetMemoryInfoList {
				typedItem, ok := item.(*StateFulSetMemoryInfo)
				if !ok {
					return fmt.Errorf("unexpected type in statefulsetMemoryInfoList, type is %s", reflect.TypeOf(item))
				}
				statefulsetMemoryInfoListTyped[i] = *typedItem
			}
			namespacememoryinfo.StateFulSetMemoryInfoLists = statefulsetMemoryInfoListTyped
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
func processWorkloadsMemory(v1api v1.API, clientset *kubernetes.Clientset, ctx context.Context, workloads []interface{}, ns string, workloadType string) ([]interface{}, []WasteMemoryInfoUnit, error) {
	var memoryInfoList []interface{}
	var wasteInfoList []WasteMemoryInfoUnit
	eg, egCtx := errgroup.WithContext(ctx)
	eg.SetLimit(concurrentlimit)
	mu := &sync.Mutex{}
	for _, workload := range workloads {
		workload := workload
		eg.Go(func() error {
			var name string			
			var selector string
			switch w := workload.(type) {
			case k8sv1.Deployment:
				name = w.Name
				selector = fmt.Sprintf("app=%s", w.Name)
			case k8sv1.StatefulSet:
				name = w.Name
				selector = fmt.Sprintf("app=%s", w.Name)
			default:
				return fmt.Errorf("unsupported workload type")
			}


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
            log.Debug().Msgf("the podMemoryInfoLists is %+v", podMemoryInfoLists)
			switch c := singleMemoryInfo.(type) {
			case *DeploymentMemoryInfo:
				c.podMemoryInfoLists = podMemoryInfoLists
			case *StateFulSetMemoryInfo:
				c.PodMemoryInfoLists = podMemoryInfoLists
			}

			for podname, podinfo := range podMemoryInfoLists {
				for containername, containerinfo := range podinfo.ContainerInfoLists {
					log.Debug().Msgf("in namespace %s %s %s pod %s container %s memory info is %+v", ns, workloadType, name, podname, containername, containerinfo)
					log.Debug().Msgf("in namespace %s %s %s pod %s waste memory is %f", ns, workloadType, name, podname, CalcuateMemoryWaste(*containerinfo))
				}
			}
			for podname, podinfo := range podMemoryInfoLists {
				for containername, maxmemoryusage := range podinfo.ContainerMaxResourceUsage {
					log.Debug().Msgf("in namespace %s %s %s pod %s container %s the max memory usage is %f", ns, workloadType, name, podname, containername, maxmemoryusage)
				}
			}

			mu.Lock()
			memoryInfoList = append(memoryInfoList, singleMemoryInfo)
			wastememoryinfo := WasteMemoryInfoUnit{NamespaceName: ns, SubjectName: name, PodMemoryInfoLists: podMemoryInfoLists}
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
