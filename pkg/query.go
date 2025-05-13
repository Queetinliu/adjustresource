package pkg

import (
	"context"
	"fmt"
	//"reflect"
	"slices"
	"sync"

	"github.com/prometheus/client_golang/api"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/rs/zerolog/log"
	"golang.org/x/sync/errgroup"
	k8sv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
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

func GetPrometheusAPi(clusterctx string) (v1.API, error) {
	promClient, err := api.NewClient(api.Config{
		Address: clusterctxprometheusmap[clusterctx],
	})
	if err != nil {
		return nil, err
	}
	return v1.NewAPI(promClient), nil

}

func processWorkload[T ResourceInfo, Q ResourceQuery[T]](v1api v1.API, clientset *kubernetes.Clientset, ctx context.Context, workload interface{}, ns string, newQuery func() Q) (UnitResourceInfo[T], error) {
	unitresourceinfo := UnitResourceInfo[T]{}
	var labels map[string]string
	var name string
	switch w := workload.(type) {
	case k8sv1.Deployment:
		labels = w.Spec.Selector.MatchLabels
		name = w.Name
	case k8sv1.StatefulSet:
		labels = w.Spec.Selector.MatchLabels
		name = w.Name
	case k8sv1.DaemonSet:
		labels = w.Spec.Selector.MatchLabels
		name = w.Name
	default:
		return unitresourceinfo, fmt.Errorf("unsupported workload type: %T", workload)
	}
	unitresourceinfo.WorkLoad.Name = name
	unitresourceinfo.WorkLoad.Type = fmt.Sprintf("%T", workload)
	unitresourceinfo.WorkLoad.Namespace = ns
	var podlist corev1.PodList
	for key, value := range labels {
		labelselector := fmt.Sprintf("%s=%s", key, value)
		pods, err := clientset.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: labelselector})
		if err != nil {
			return unitresourceinfo, err
		}
		var runningpods []corev1.Pod
		for _, pod := range pods.Items {
			if pod.Status.Phase == corev1.PodRunning {
				runningpods = append(runningpods, pod)
			}
		}
		podlist.Items = append(podlist.Items, runningpods...)
	}
	podResourceInfoMap, err := GetPodsResourceInfo(v1api, clientset, ctx, &podlist, ns, newQuery)
	if err != nil {
		return unitresourceinfo, err
	}
	unitresourceinfo.PodResourceInfoLists = podResourceInfoMap
	unitresourceinfo.GetContainerMaxUsage(unitresourceinfo.PodResourceInfoLists)
	unitresourceinfo.Wasted = CalcuateWasteByUnit(unitresourceinfo.PodResourceInfoLists)
	//log.Debug().Msgf("the unitresourceinfo is %#v", unitresourceinfo)
	return unitresourceinfo, err
}

func processWorkloadCpu(v1api v1.API, clientset *kubernetes.Clientset, ctx context.Context, workload interface{}, ns string) (UnitCpuResourceInfo, error) {
	unitResourceInfo, err := processWorkload(v1api, clientset, ctx, workload, ns, func() ResourceQuery[*ContainerCpuResourceInfo] { return NewPodCpuQuery() })
	if err != nil {
		return UnitCpuResourceInfo{}, err
	}
	return UnitCpuResourceInfo{UnitResourceInfo: unitResourceInfo}, nil
}

func processWorkloadMemory(v1api v1.API, clientset *kubernetes.Clientset, ctx context.Context, workload interface{}, ns string) (UnitMemoryResourceInfo, error) {
	unitResourceInfo, err := processWorkload(v1api, clientset, ctx, workload, ns, func() ResourceQuery[*ContainerMemoryResourceInfo] { return NewPodMemoryQuery() })
	if err != nil {
		return UnitMemoryResourceInfo{}, err
	}
	return UnitMemoryResourceInfo{UnitResourceInfo: unitResourceInfo}, nil
}

func QueryResouce[T ResourceInfo](clientset *kubernetes.Clientset, clusterctx string, namespaces []string, resourcetype string) ([]NamespaceResourceInfo[T], []UnitResourceInfo[T], error) {
	ctx := context.Background()
	v1api, err := GetPrometheusAPi(clusterctx)
	if err != nil {
		return nil, nil, err
	}
	namespaceresourceinfolist := make([]NamespaceResourceInfo[T], 0)
	unitresourceinfolist := make([]UnitResourceInfo[T], 0)
	nseg, nsegctx := errgroup.WithContext(ctx)
	nseg.SetLimit(concurrentlimit)
	nsmu := &sync.Mutex{}
	for _, ns := range namespaces {
		ns := ns
		var namespaceresourceinfo NamespaceResourceInfo[T]
		namespaceresourceinfo.NamespaceName = ns
		//unitresourcemap := make(map[string]UnitResourceInfo[T])
		// define a sync.map for the unitresmap
		unitresourcemap := make(map[string]UnitResourceInfo[T])
		var syncunitresmap sync.Map
		nseg.Go(func() error {
			// exclude some namespaces
			if slices.Contains(excludenamespaces, ns) {
				return nil
			}

			//unitresourceinfolist := make([]UnitResourceInfo[T], 0)

			// Process Deployments and StatefulSets
			deployments, err := clientset.AppsV1().Deployments(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			//deploymentsInterface := make([]interface{}, len(deployments.Items))
			deployeg, deployegctx := errgroup.WithContext(nsegctx)
			deployeg.SetLimit(concurrentlimit)
			deploymu := &sync.Mutex{}
			for _, item := range deployments.Items {
				item := item
				deployeg.Go(func() error {
					// deploymentsInterface[i] = item
					unitresourceinfo, err := processWorkloadResource(v1api, clientset, deployegctx, item, ns, resourcetype)
					if err != nil {
						return err
					}
					typedUnitResourceInfo, ok := unitresourceinfo.(UnitResourceInfo[T])
					if !ok {
						return fmt.Errorf("unexpected type for unit resource info: %T,expected %T", unitresourceinfo, *new(UnitResourceInfo[T]))

					}
					// maybe the item is the same in different namespace,so we use ns to ensure it's unique
					// unitresourcemap[fmt.Sprintf("%s-%s", ns, item.Name)] = typedUnitResourceInfo
					syncunitresmap.Store(fmt.Sprintf("%s-%s", ns, item.Name), typedUnitResourceInfo)
					deploymu.Lock()
					unitresourceinfolist = append(unitresourceinfolist, typedUnitResourceInfo)
					defer deploymu.Unlock()
					return nil
					//unitresourceinfolist = append(unitresourceinfolist, typedUnitResourceInfo)
				})
			}
			err = deployeg.Wait()
			if err != nil {
				return err
			}
			syncunitresmap.Range(func(key, value interface{}) bool {
				unitresourcemap[key.(string)] = value.(UnitResourceInfo[T])
				return true
			})

			statefulsets, err := clientset.AppsV1().StatefulSets(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			statefulseteg, statefulsetegctx := errgroup.WithContext(nsegctx)
			statefulseteg.SetLimit(concurrentlimit)
			statefulsetmu := &sync.Mutex{}
			//statefulsetsInterface := make([]interface{}, len(statefulsets.Items))
			for _, item := range statefulsets.Items {
				item := item
				statefulseteg.Go(func() error {
					// statefulsetsInterface[i] = item
					unitresourceinfo, err := processWorkloadResource(v1api, clientset, statefulsetegctx, item, ns, resourcetype)
					if err != nil {
						return err
					}

					typedUnitResourceInfo, ok := unitresourceinfo.(UnitResourceInfo[T])
					if !ok {
						return fmt.Errorf("unexpected type for unit resource info: %T", unitresourceinfo)
					}
					statefulsetmu.Lock()
					// unitresourcemap[fmt.Sprintf("%s-%s", ns, item.Name)] = typedUnitResourceInfo
					unitresourceinfolist = append(unitresourceinfolist, typedUnitResourceInfo)
					defer statefulsetmu.Unlock()
					syncunitresmap.LoadOrStore(fmt.Sprintf("%s-%s", ns, item.Name), unitresourceinfo)
					return nil
				})
			}
			err = statefulseteg.Wait()
			if err != nil {
				return err
			}
			syncunitresmap.Range(func(key, value interface{}) bool {
				unitresourcemap[key.(string)] = value.(UnitResourceInfo[T])
				return true
			})

			daemonsets, err := clientset.AppsV1().DaemonSets(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			daemonseteg, daemonsetegctx := errgroup.WithContext(nsegctx)
			daemonseteg.SetLimit(concurrentlimit)
			daemonsetmu := &sync.Mutex{}
			//daemonsetsInterface := make([]interface{}, len(daemonsets.Items))
			for _, item := range daemonsets.Items {
				item := item
				daemonseteg.Go(func() error {
					// daemonsetsInterface[i] = item
					unitresourceinfo, err := processWorkloadResource(v1api, clientset, daemonsetegctx, item, ns, resourcetype)
					if err != nil {
						return err
					}
					typedUnitResourceInfo, ok := unitresourceinfo.(UnitResourceInfo[T])
					if !ok {
						return fmt.Errorf("unexpected type for unit resource info: %T", unitresourceinfo)
					}
					// unitresourcemap[fmt.Sprintf("%s-%s", ns, item.Name)] = typedUnitResourceInfo
					daemonsetmu.Lock()
					unitresourceinfolist = append(unitresourceinfolist, typedUnitResourceInfo)
					defer daemonsetmu.Unlock()
					syncunitresmap.LoadOrStore(fmt.Sprintf("%s-%s", ns, item.Name), typedUnitResourceInfo)
					return nil
				})

			}
			err = daemonseteg.Wait()
			if err != nil {
				return err
			}
			syncunitresmap.Range(func(key, value interface{}) bool {
				unitresourcemap[key.(string)] = value.(UnitResourceInfo[T])
				return true
			})

			namespaceresourceinfo.UnitResourceInfoLists = unitresourcemap
			log.Debug().Msgf("the namespaceresourceinfo is %#v", namespaceresourceinfo)
			nsmu.Lock()
			namespaceresourceinfolist = append(namespaceresourceinfolist, namespaceresourceinfo)
			defer nsmu.Unlock()
			return nil
		})

	}
	err = nseg.Wait()
	if err != nil {
		return nil, nil, err
	}
	return namespaceresourceinfolist, unitresourceinfolist, nil
}

func processWorkloadResource(v1api v1.API, clientset *kubernetes.Clientset, ctx context.Context, workload interface{}, ns string, resourcetype string) (interface{}, error) {
	switch resourcetype {
	case "cpu":
		//unitresourceinfo, err := processWorkloadCpu(v1api, clientset, ctx, workload, ns)
		//if err != nil {
		//	return nil, err
		//}
		//return unitresourceinfo, nil
		//return processWorkloadCpu(v1api, clientset, ctx, workload, ns)
		cpuResourceInfo, err := processWorkloadCpu(v1api, clientset, ctx, workload, ns)
		if err != nil {
			return nil, err
		}
		// Assuming cpuResourceInfo is of a concrete type like UnitCpuResourceInfo
		// You need to adapt this part based on your actual UnitCpuResourceInfo structure
		//typedCpuResourceInfo, ok := cpuResourceInfo.(UnitCpuResourceInfo) // Replace UnitCpuResourceInfo with your actual type
		//if !ok {
		//	return nil, fmt.Errorf("unexpected type from processWorkloadCpu: %T", cpuResourceInfo)
		//}
		unitResourceInfo := UnitResourceInfo[*ContainerCpuResourceInfo]{
			WorkLoad:                  cpuResourceInfo.WorkLoad,                  // Adapt field names as needed
			ContainerMaxResourceUsage: cpuResourceInfo.ContainerMaxResourceUsage, // Adapt field names
			PodResourceInfoLists:      cpuResourceInfo.PodResourceInfoLists,      // Adapt field names
			Wasted:                    cpuResourceInfo.Wasted,
		}
		return unitResourceInfo, nil
	case "memory":
		memoryResourceInfo, err := processWorkloadMemory(v1api, clientset, ctx, workload, ns)
		if err != nil {
			return nil, err
		}
		// Assuming cpuResourceInfo is of a concrete type like UnitCpuResourceInfo
		// You need to adapt this part based on your actual UnitCpuResourceInfo structure
		//typedCpuResourceInfo, ok := cpuResourceInfo.(UnitCpuResourceInfo) // Replace UnitCpuResourceInfo with your actual type
		//if !ok {
		//	return nil, fmt.Errorf("unexpected type from processWorkloadCpu: %T", cpuResourceInfo)
		//}
		unitResourceInfo := UnitResourceInfo[*ContainerMemoryResourceInfo]{
			WorkLoad:                  memoryResourceInfo.WorkLoad,                  // Adapt field names as needed
			ContainerMaxResourceUsage: memoryResourceInfo.ContainerMaxResourceUsage, // Adapt field names
			PodResourceInfoLists:      memoryResourceInfo.PodResourceInfoLists,      // Adapt field names
			Wasted:                    memoryResourceInfo.Wasted,
		}
		return unitResourceInfo, nil
		//return processWorkloadMemory(v1api, clientset, ctx, workload, ns)
		//unitresourceinfo, err := processWorkloadMemory(v1api, clientset, ctx, workload, ns)
		//if err != nil {
		//	return nil, err
		//}
		//return unitresourceinfo, nil
	default:
		return nil, fmt.Errorf("unsupported resource type: %s", resourcetype)
	}
}
