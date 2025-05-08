package pkg

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"sync"

	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/rs/zerolog/log"
	"golang.org/x/sync/errgroup"
	k8sv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)


func QueryResouce[T ResourceInfo](clientset *kubernetes.Clientset, clusterctx string, namespaces []string) ([]NamespaceResourceInfo[T], []UnitResourceInfo[T], error) {
	ctx := context.Background()
	v1api, err := GetPrometheusAPi(clusterctx)
	if err != nil {
		return []NamespaceResourceInfo[T]{}, []UnitResourceInfo[T]{}, err
	}
	namespaceresourceinfolist := make([]NamespaceResourceInfo[T],0)
	unitresourceinfolist := make([]UnitResourceInfo[T], 0)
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
			var namespaceresourceinfo NamespaceCpuInfo
			namespaceresourceinfo.Name = ns

			// Process Deployments
			deployments, err := clientset.AppsV1().Deployments(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			deploymentsInterface := make([]interface{}, len(deployments.Items))
			for i, item := range deployments.Items {
				deploymentsInterface[i] = item
			}

			deployCpuInfoList, deployWasteInfoList, err := processWorkloadsCpu(v1api, clientset, nsegctx, deploymentsInterface, ns, "deployment")
			if err != nil {
				return err
			}
			//deployCpuInfoListTyped := make([]CpuInfo, len(deployCpuInfoList))
			for _, item := range deployCpuInfoList {
				typedItem, ok := item.(*CpuInfo)
				if !ok {
					return fmt.Errorf("unexpected type in deployCpuInfoList, type is %s", reflect.TypeOf(item))
				}
				namespacecpuinfo.CpuInfoLists = append(namespacecpuinfo.CpuInfoLists, *typedItem)
				//deployCpuInfoListTyped[i] = *typedItem
			}
			//log.Debug().Msgf("the deployCpuInfoListTyped is %#v", deployCpuInfoListTyped)
			//namespacecpuinfo.CpuInfoLists = append(namespacecpuinfo.CpuInfoLists, deployCpuInfoListTyped)
			wastecpuinfounitlists = append(wastecpuinfounitlists, deployWasteInfoList...)

			// Process StatefulSets
			statefulsets, err := clientset.AppsV1().StatefulSets(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			statefulsetsInterface := make([]interface{}, len(statefulsets.Items))
			for i, item := range statefulsets.Items {
				statefulsetsInterface[i] = item
			}

			statefulsetCpuInfoList, statefulsetWasteInfoList, err := processWorkloadsCpu(v1api, clientset, nsegctx, statefulsetsInterface, ns, "statefulset")
			if err != nil {
				return err
			}
			//statefulsetCpuInfoListTyped := make([]CpuInfo, len(statefulsetCpuInfoList))
			for _, item := range statefulsetCpuInfoList {
				typedItem, ok := item.(*CpuInfo)
				if !ok {
					return fmt.Errorf("unexpected type in statefulsetCpuInfoList, type is %s", reflect.TypeOf(item))
				}
				namespacecpuinfo.CpuInfoLists = append(namespacecpuinfo.CpuInfoLists, *typedItem)
				//statefulsetCpuInfoListTyped[i] = *typedItem
			}
			//log.Debug().Msgf("the statefulsetCpuInfoListTyped is %#v", statefulsetCpuInfoListTyped)
			//namespacecpuinfo.CpuInfoLists = statefulsetCpuInfoListTyped

			namespacecpuinfo.Wasted = CalcuateWasteByNamespace(namespacecpuinfo)
			log.Debug().Msgf("the namespacecpuinfo is %#v", namespacecpuinfo)
			nsmu.Lock()
			wastecpuinfounitlists = append(wastecpuinfounitlists, statefulsetWasteInfoList...)
			namespacecpuinfolist = append(namespacecpuinfolist, namespacecpuinfo)
			nsmu.Unlock()
			return nil
		})



	}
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
			namespacecpuinfo.Name = ns

			// Process Deployments
			deployments, err := clientset.AppsV1().Deployments(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			deploymentsInterface := make([]interface{}, len(deployments.Items))
			for i, item := range deployments.Items {
				deploymentsInterface[i] = item
			}

			deployCpuInfoList, deployWasteInfoList, err := processWorkloadsCpu(v1api, clientset, nsegctx, deploymentsInterface, ns, "deployment")
			if err != nil {
				return err
			}
			//deployCpuInfoListTyped := make([]CpuInfo, len(deployCpuInfoList))
			for _, item := range deployCpuInfoList {
				typedItem, ok := item.(*CpuInfo)
				if !ok {
					return fmt.Errorf("unexpected type in deployCpuInfoList, type is %s", reflect.TypeOf(item))
				}
				namespacecpuinfo.CpuInfoLists = append(namespacecpuinfo.CpuInfoLists, *typedItem)
				//deployCpuInfoListTyped[i] = *typedItem
			}
			//log.Debug().Msgf("the deployCpuInfoListTyped is %#v", deployCpuInfoListTyped)
			//namespacecpuinfo.CpuInfoLists = append(namespacecpuinfo.CpuInfoLists, deployCpuInfoListTyped)
			wastecpuinfounitlists = append(wastecpuinfounitlists, deployWasteInfoList...)

			// Process StatefulSets
			statefulsets, err := clientset.AppsV1().StatefulSets(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			statefulsetsInterface := make([]interface{}, len(statefulsets.Items))
			for i, item := range statefulsets.Items {
				statefulsetsInterface[i] = item
			}

			statefulsetCpuInfoList, statefulsetWasteInfoList, err := processWorkloadsCpu(v1api, clientset, nsegctx, statefulsetsInterface, ns, "statefulset")
			if err != nil {
				return err
			}
			//statefulsetCpuInfoListTyped := make([]CpuInfo, len(statefulsetCpuInfoList))
			for _, item := range statefulsetCpuInfoList {
				typedItem, ok := item.(*CpuInfo)
				if !ok {
					return fmt.Errorf("unexpected type in statefulsetCpuInfoList, type is %s", reflect.TypeOf(item))
				}
				namespacecpuinfo.CpuInfoLists = append(namespacecpuinfo.CpuInfoLists, *typedItem)
				//statefulsetCpuInfoListTyped[i] = *typedItem
			}
			//log.Debug().Msgf("the statefulsetCpuInfoListTyped is %#v", statefulsetCpuInfoListTyped)
			//namespacecpuinfo.CpuInfoLists = statefulsetCpuInfoListTyped

			namespacecpuinfo.Wasted = CalcuateWasteByNamespace(namespacecpuinfo)
			log.Debug().Msgf("the namespacecpuinfo is %#v", namespacecpuinfo)
			nsmu.Lock()
			wastecpuinfounitlists = append(wastecpuinfounitlists, statefulsetWasteInfoList...)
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

// processWorkloads processes a list of deployments or statefulsets
func processWorkloadsCpu(v1api v1.API, clientset *kubernetes.Clientset, ctx context.Context, workloads []interface{}, ns string, workloadType string) ([]interface{}, []WasteCpuInfoUnit, error) {
	var cpuInfoList []interface{}
	var wasteInfoList []WasteCpuInfoUnit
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
				log.Debug().Msgf("the workload type is %s", w)
				return fmt.Errorf("unsupported workload type")
			}

			singleCpuInfo := &CpuInfo{
				WorkLoad: WorkLoad{
					Type: workloadType,
					Name: name,
				},
			}
			//}

			pods, err := clientset.CoreV1().Pods(ns).List(egCtx, metav1.ListOptions{LabelSelector: selector})
			if err != nil {
				return err
			}

			// if there is no pod in the deployment, skip it
			if len(pods.Items) == 0 {
				log.Debug().Msgf("in namespace %s %s %s has no pod", ns, workloadType, name)
				return nil
			}
			podCpuInfoLists, err := GetPodsMaxContainerCpuUsage(v1api, clientset, ctx, pods, ns)
			if err != nil {
				return err
			}

			singleCpuInfo.PodCpuInfoLists = podCpuInfoLists

			logCpuUsage(ns, workloadType, name, podCpuInfoLists)
			mu.Lock()
			cpuInfoList = append(cpuInfoList, singleCpuInfo)
			//wastecpuinfo := WasteCpuInfoUnit{NamespaceName: ns, SubjectName: name, PodCpuInfoLists: podCpuInfoLists}
			wastecpuinfo := WasteCpuInfoUnit{NameSpaceWastedWithSubjectName: NameSpaceWastedWithSubjectName{NameSpaceWasted: NameSpaceWasted{Name: ns}, SubjectName: name}, PodCpuInfoLists: podCpuInfoLists}
			podCpuInfoMap := make(map[string]PodResourceInfo[*ContainerCpuResourceInfo])
			for key, value := range podCpuInfoLists {
				podCpuInfoMap[key] = value.PodResourceInfo
			}
			wastecpuinfo.Wasted = CalcuateWasteByUnit(podCpuInfoMap)

			//wastecpuinfo.WastedCpu = CalcuateWasteByUnit(wastecpuinfo.PodCpuInfoLists)
			wasteInfoList = append(wasteInfoList, wastecpuinfo)
			mu.Unlock()
			return nil
		})
	}
	err := eg.Wait()
	if err != nil {
		return nil, nil, err
	}
	return cpuInfoList, wasteInfoList, nil
}
func logCpuUsage(ns string, workloadType string, name string, podCpuInfoLists map[string]PodCpuInfo) {
	for podname, podinfo := range podCpuInfoLists {
		for containername, containerinfo := range podinfo.ContainerInfoLists {
			log.Debug().Msgf("in namespace %s %s %s pod %s container %s cpu info is %+v", ns, workloadType, name, podname, containername, containerinfo)
			log.Debug().Msgf("in namespace %s %s %s pod %s waste cpu is %f", ns, workloadType, name, podname, CalcuateWaste(containerinfo))
		}
	}
	for podname, podinfo := range podCpuInfoLists {
		for containername, maxcpuusage := range podinfo.ContainerMaxResourceUsage {
			log.Debug().Msgf("in namespace %s %s %s pod %s container %s the max cpu usage is %f", ns, workloadType, name, podname, containername, maxcpuusage)
		}
	}
}
