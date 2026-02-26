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
	apimachinery_labels "k8s.io/apimachinery/pkg/labels"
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

// 处理负载
func processWorkload[T ResourceInfo, Q ResourceQuery[T]](wlparams ProcessWorkloadParams, newQuery func() Q) (UnitResourceInfo[T], error) {
	unitresourceinfo := UnitResourceInfo[T]{}
	var labels map[string]string
	var name string
	switch w := wlparams.WorkLoad.(type) {
	case *k8sv1.Deployment:
		labels = w.Spec.Selector.MatchLabels
		name = w.Name
	case *k8sv1.StatefulSet:
		labels = w.Spec.Selector.MatchLabels
		name = w.Name
	case *k8sv1.DaemonSet:
		labels = w.Spec.Selector.MatchLabels
		name = w.Name
	default:
		return unitresourceinfo, fmt.Errorf("unsupported workload type: %T", wlparams.WorkLoad)
	}
	unitresourceinfo.WorkLoad.Name = name
	unitresourceinfo.WorkLoad.Type = fmt.Sprintf("%T", wlparams.WorkLoad)
	unitresourceinfo.WorkLoad.Namespace = wlparams.Namespace
	realpodlist, err := getrealpodlist[T, Q](labels, wlparams.Clientset, wlparams.Ctx, wlparams.Namespace)
	if err != nil {
		return unitresourceinfo, err
	}

	log.Debug().Msgf("in namespace %s for %s the pod number is %d", wlparams.Namespace, name, len(realpodlist.Items))
	podResourceInfoMap, err := GetPodsResourceInfo(wlparams, &realpodlist, newQuery)
	if err != nil {
		return unitresourceinfo, err
	}
	unitresourceinfo.PodResourceInfoLists = podResourceInfoMap
	unitresourceinfo.GetContainerMaxUsage(unitresourceinfo.PodResourceInfoLists)
	unitresourceinfo.Wasted = CalcuateWasteByUnit(unitresourceinfo.PodResourceInfoLists)
	return unitresourceinfo, err
}

func getrealpodlist[T ResourceInfo, Q ResourceQuery[T]](labels map[string]string, clientset *kubernetes.Clientset, ctx context.Context, ns string) (corev1.PodList, error) {
	// By creating a single selector from all labels, we can query K8s once.
	// This is more efficient than querying for each label and finding the intersection.
	selector := apimachinery_labels.SelectorFromSet(labels)
	pods, err := clientset.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: selector.String()})
	if err != nil {
		return corev1.PodList{}, err
	}

	var realpodlist corev1.PodList
	for _, pod := range pods.Items {
		if pod.Status.Phase == corev1.PodRunning {
			realpodlist.Items = append(realpodlist.Items, pod)
		}
	}

	return realpodlist, nil
}

func processWorkloadCpu(wlparams ProcessWorkloadParams) (UnitCpuResourceInfo, error) {
	unitResourceInfo, err := processWorkload(wlparams, func() ResourceQuery[*ContainerCpuResourceInfo] { return PodCpuQueryNew() })
	if err != nil {
		return UnitCpuResourceInfo{}, err
	}
	return UnitCpuResourceInfo{UnitResourceInfo: unitResourceInfo}, nil
}

func processWorkloadMemory(wlparams ProcessWorkloadParams) (UnitMemoryResourceInfo, error) {
	unitResourceInfo, err := processWorkload(wlparams, func() ResourceQuery[*ContainerMemoryResourceInfo] { return PodMemoryQueryNew() })
	if err != nil {
		return UnitMemoryResourceInfo{}, err
	}
	return UnitMemoryResourceInfo{UnitResourceInfo: unitResourceInfo}, nil
}

func QueryResouce[T ResourceInfo](clientset *kubernetes.Clientset, clusterctx string, namespaces []string, resourcetype string) ([]UnitResourceInfo[T], error) {
	ctx := context.Background()
	v1api, err := GetPrometheusAPi(clusterctx)
	if err != nil {
		return nil, err
	}
	unitresourceinfolist := make([]UnitResourceInfo[T], 0)
	nseg, nsegctx := errgroup.WithContext(ctx)
	nseg.SetLimit(concurrentlimit)
	//nsmu := &sync.Mutex{}
	for _, ns := range namespaces {
		ns := ns
		// define a sync.map for the unitresmap
		unitresourcemap := make(map[string]UnitResourceInfo[T])
		var syncunitresmap sync.Map
		nseg.Go(func() error {
			// exclude some namespaces
			if slices.Contains(excludenamespaces, ns) {
				return nil
			}

			processdeploymentwdparams := ProcessWorkloadParams{
				PrometheusApi: v1api,
				ClusterCtx:    clusterctx,
				Clientset:     clientset,
				Ctx:           nsegctx,
				Namespace:     ns,
			}

			deployments, err := clientset.AppsV1().Deployments(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			err = processresouce(nsegctx, *deployments, &unitresourceinfolist, unitresourcemap, &syncunitresmap, resourcetype, processdeploymentwdparams)
			if err != nil {
				return err
			}
			statefulsets, err := clientset.AppsV1().StatefulSets(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			err = processresouce(nsegctx, *statefulsets, &unitresourceinfolist, unitresourcemap, &syncunitresmap, resourcetype, processdeploymentwdparams)
			if err != nil {
				return err
			}

			daemonsets, err := clientset.AppsV1().DaemonSets(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			err = processresouce(nsegctx, *daemonsets, &unitresourceinfolist, unitresourcemap, &syncunitresmap, resourcetype, processdeploymentwdparams)
			return err
		})
	}
	err = nseg.Wait()
	if err != nil {
		return nil, err
	}
	return unitresourceinfolist, nil
}

// 这里处理不同的负载，包括deployment,statefulset和daemonset
func processresouce[T ResourceInfo, WL any](nsegctx context.Context, wl WL, unitresourceinfolist *[]UnitResourceInfo[T], unitresourcemap map[string]UnitResourceInfo[T], syncunitresmap *sync.Map, resourcetype string, wd ProcessWorkloadParams) error {
	eg, egctx := errgroup.WithContext(nsegctx)
	eg.SetLimit(concurrentlimit)
	prmu := &sync.Mutex{}

	var items []interface{}
	switch v := any(wl).(type) {
	case k8sv1.DeploymentList:
		for i := range v.Items {
			items = append(items, &v.Items[i])
		}
	case k8sv1.StatefulSetList:
		for i := range v.Items {
			items = append(items, &v.Items[i])
		}
	case k8sv1.DaemonSetList:
		for i := range v.Items {
			items = append(items, &v.Items[i])
		}
	default:
		return fmt.Errorf("unsupported workload list type: %T", v)
	}

	for _, item := range items {
		item := item
		eg.Go(func() error {
			unitresourceinfo, err := processWorkloadResource(ProcessWorkloadParams{
				PrometheusApi: wd.PrometheusApi,
				ClusterCtx:    wd.ClusterCtx,
				Clientset:     wd.Clientset,
				Ctx:           egctx,
				WorkLoad:      item,
				Namespace:     wd.Namespace,
			}, resourcetype)
			if err != nil {
				return err
			}

			typedUnitResourceInfo, ok := unitresourceinfo.(UnitResourceInfo[T])
			if !ok {
				return fmt.Errorf("unexpected type for unit resource info: %T", unitresourceinfo)
			}
			prmu.Lock()
			*unitresourceinfolist = append(*unitresourceinfolist, typedUnitResourceInfo)
			defer prmu.Unlock()
			// To get name, we need to assert to metav1.Object
			obj, ok := item.(metav1.Object)
			if !ok {
				return fmt.Errorf("item is not a metav1.Object")
			}
			syncunitresmap.LoadOrStore(fmt.Sprintf("%s-%s", wd.Namespace, obj.GetName()), unitresourceinfo)
			return nil
		})
	}
	err := eg.Wait()
	if err != nil {
		return err
	}
	syncunitresmap.Range(func(key, value interface{}) bool {
		unitresourcemap[key.(string)] = value.(UnitResourceInfo[T])
		return true
	})
	return nil
}

// 处理负载，按类型处理
func processWorkloadResource(wkparams ProcessWorkloadParams, resourcetype string) (interface{}, error) {
	switch resourcetype {
	case "cpu":
		cpuResourceInfo, err := processWorkloadCpu(wkparams)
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
		memoryResourceInfo, err := processWorkloadMemory(wkparams)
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
