package pkg

import (
	"context"
	"fmt"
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

func processWorkload[T ResourceInfo, Q ResourceQuery[T]](v1api v1.API, clusterctx string, clientset *kubernetes.Clientset, ctx context.Context, workload interface{}, ns string, newQuery func() Q) (UnitResourceInfo[T], error) {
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
	var realpodlist corev1.PodList
	var allpods []corev1.Pod

	labelpodmap := make(map[string][]string)
	for key, value := range labels {
		labelselector := fmt.Sprintf("%s=%s", key, value)
		pods, err := clientset.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: labelselector})
		if err != nil {
			return unitresourceinfo, err
		}
		var runningpods []string
		for _, pod := range pods.Items {
			if pod.Status.Phase == corev1.PodRunning {
				found := false
				for _, p := range allpods {
					if pod.Name == p.Name {
						found = true
					}
				}
				if !found {
					allpods = append(allpods, pod)
				}
				runningpods = append(runningpods, pod.Name)
			}
		}
		labelpodmap[labelselector] = runningpods
		//podlist.Items = append(podlist.Items, runningpods...)
	}
	podlists := make([][]string, len(labelpodmap))
	i := 0
	for _, podlist := range labelpodmap {
		podlists[i] = podlist
		i++
	}
	results := Intersection(podlists...)
	for _, result := range results {
		for _, p := range allpods {
			if p.Name == result {
				realpodlist.Items = append(realpodlist.Items, p)
			}
		}
	}

	log.Debug().Msgf("in namespace %s for %s the pod number is %d", ns, name, len(realpodlist.Items))
	podResourceInfoMap, err := GetPodsResourceInfo(v1api, clientset, clusterctx, ctx, &realpodlist, ns, newQuery)
	if err != nil {
		return unitresourceinfo, err
	}
	unitresourceinfo.PodResourceInfoLists = podResourceInfoMap
	unitresourceinfo.GetContainerMaxUsage(unitresourceinfo.PodResourceInfoLists)
	unitresourceinfo.Wasted = CalcuateWasteByUnit(unitresourceinfo.PodResourceInfoLists)
	return unitresourceinfo, err
}

// from https://www.yellowduck.be/posts/intersecting-multiple-slices
func Intersection[T comparable](slices ...[]T) []T {
	counts := map[T]int{}
	result := []T{}

	for _, slice := range slices {
		for _, val := range slice {
			counts[val]++
		}
	}

	for val, count := range counts {
		if count == len(slices) {
			result = append(result, val)
		}
	}

	return result
}

func processWorkloadCpu(v1api v1.API, clusterctx string, clientset *kubernetes.Clientset, ctx context.Context, workload interface{}, ns string) (UnitCpuResourceInfo, error) {
	unitResourceInfo, err := processWorkload(v1api, clusterctx, clientset, ctx, workload, ns, func() ResourceQuery[*ContainerCpuResourceInfo] { return PodCpuQueryNew() })
	if err != nil {
		return UnitCpuResourceInfo{}, err
	}
	return UnitCpuResourceInfo{UnitResourceInfo: unitResourceInfo}, nil
}

func processWorkloadMemory(v1api v1.API, clusterctx string, clientset *kubernetes.Clientset, ctx context.Context, workload interface{}, ns string) (UnitMemoryResourceInfo, error) {
	unitResourceInfo, err := processWorkload(v1api, clusterctx, clientset, ctx, workload, ns, func() ResourceQuery[*ContainerMemoryResourceInfo] { return PodMemoryQueryNew() })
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

			// Process Deployments and StatefulSets
			deployments, err := clientset.AppsV1().Deployments(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			deployeg, deployegctx := errgroup.WithContext(nsegctx)
			deployeg.SetLimit(concurrentlimit)
			deploymu := &sync.Mutex{}
			for _, item := range deployments.Items {
				item := item
				deployeg.Go(func() error {
					unitresourceinfo, err := processWorkloadResource(v1api, clusterctx, clientset, deployegctx, item, ns, resourcetype)
					if err != nil {
						return err
					}
					typedUnitResourceInfo, ok := unitresourceinfo.(UnitResourceInfo[T])
					if !ok {
						return fmt.Errorf("unexpected type for unit resource info: %T,expected %T", unitresourceinfo, *new(UnitResourceInfo[T]))

					}
					syncunitresmap.Store(fmt.Sprintf("%s-%s", ns, item.Name), typedUnitResourceInfo)
					deploymu.Lock()
					unitresourceinfolist = append(unitresourceinfolist, typedUnitResourceInfo)
					defer deploymu.Unlock()
					return nil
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

			for _, item := range statefulsets.Items {
				item := item
				statefulseteg.Go(func() error {
					unitresourceinfo, err := processWorkloadResource(v1api, clusterctx, clientset, statefulsetegctx, item, ns, resourcetype)
					if err != nil {
						return err
					}

					typedUnitResourceInfo, ok := unitresourceinfo.(UnitResourceInfo[T])
					if !ok {
						return fmt.Errorf("unexpected type for unit resource info: %T", unitresourceinfo)
					}
					statefulsetmu.Lock()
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
			for _, item := range daemonsets.Items {
				item := item
				daemonseteg.Go(func() error {
					unitresourceinfo, err := processWorkloadResource(v1api, clusterctx, clientset, daemonsetegctx, item, ns, resourcetype)
					if err != nil {
						return err
					}
					typedUnitResourceInfo, ok := unitresourceinfo.(UnitResourceInfo[T])
					if !ok {
						return fmt.Errorf("unexpected type for unit resource info: %T", unitresourceinfo)
					}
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

func processWorkloadResource(v1api v1.API, clusterctx string, clientset *kubernetes.Clientset, ctx context.Context, workload interface{}, ns string, resourcetype string) (interface{}, error) {
	switch resourcetype {
	case "cpu":
		cpuResourceInfo, err := processWorkloadCpu(v1api, clusterctx, clientset, ctx, workload, ns)
		if err != nil {
			return nil, err
		}
		unitResourceInfo := UnitResourceInfo[*ContainerCpuResourceInfo]{
			WorkLoad:                  cpuResourceInfo.WorkLoad,                  // Adapt field names as needed
			ContainerMaxResourceUsage: cpuResourceInfo.ContainerMaxResourceUsage, // Adapt field names
			PodResourceInfoLists:      cpuResourceInfo.PodResourceInfoLists,      // Adapt field names
			Wasted:                    cpuResourceInfo.Wasted,
		}
		return unitResourceInfo, nil
	case "memory":
		memoryResourceInfo, err := processWorkloadMemory(v1api, clusterctx, clientset, ctx, workload, ns)
		if err != nil {
			return nil, err
		}
		unitResourceInfo := UnitResourceInfo[*ContainerMemoryResourceInfo]{
			WorkLoad:                  memoryResourceInfo.WorkLoad,                  // Adapt field names as needed
			ContainerMaxResourceUsage: memoryResourceInfo.ContainerMaxResourceUsage, // Adapt field names
			PodResourceInfoLists:      memoryResourceInfo.PodResourceInfoLists,      // Adapt field names
			Wasted:                    memoryResourceInfo.Wasted,
		}
		return unitResourceInfo, nil
	default:
		return nil, fmt.Errorf("unsupported resource type: %s", resourcetype)
	}
}
