package pkg

import (
	"context"
	"fmt"
	"os"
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

	"github.com/gocarina/gocsv"
	//"github.com/rs/zerolog/log"
	k8sapierrors "k8s.io/apimachinery/pkg/api/errors"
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
		return unitresourceinfo, fmt.Errorf("unsupported workload type in function processWorkload: %T", wlparams.WorkLoad)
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

func QueryAllNamespacesResouce[T ResourceInfo](ctx context.Context, clientset *kubernetes.Clientset, prometheusapi v1.API, clusterctx string, namespaces []string, resourcetype string) ([]UnitResourceInfo[T], error) {

	allnamespacesunitresourceinfolist := make([]UnitResourceInfo[T], 0)
	nseg, nsegctx := errgroup.WithContext(ctx)
	nseg.SetLimit(concurrentlimit)
	nsmu := &sync.Mutex{}
	for _, ns := range namespaces {
		ns := ns
		// define a sync.map for the unitresmap
		// unitresourcemap := make(map[string]UnitResourceInfo[T])
		// var syncunitresmap sync.Map
		nseg.Go(func() error {
			// exclude some namespaces
			if slices.Contains(excludenamespaces, ns) {
				return nil
			}
			namespaceunitresourceinfolist, err := QueryNamespaceResouce[T](nsegctx, clientset, prometheusapi, clusterctx, ns, resourcetype)
			if err != nil {
				return err
			}
			nsmu.Lock()
			allnamespacesunitresourceinfolist = append(allnamespacesunitresourceinfolist, namespaceunitresourceinfolist...)
			nsmu.Unlock()
			return nil

		})
	}
	err := nseg.Wait()
	if err != nil {
		return nil, err
	}
	return allnamespacesunitresourceinfolist, nil
}

func QueryNamespaceResouce[T ResourceInfo](ctx context.Context, clientset *kubernetes.Clientset, prometheusapi v1.API, clusterctx string, namespace string, resourcetype string) ([]UnitResourceInfo[T], error) {
	unitresourceinfolist := make([]UnitResourceInfo[T], 0)
	processwdparams := ProcessWorkloadParams{
		PrometheusApi: prometheusapi,
		ClusterCtx:    clusterctx,
		Clientset:     clientset,
		Ctx:           ctx,
		Namespace:     namespace,
	}
	eg, egctx := errgroup.WithContext(ctx)
	eg.SetLimit(concurrentlimit)
	mu := &sync.Mutex{}

	eg.Go(func() error {
		deployments, err := clientset.AppsV1().Deployments(namespace).List(egctx, metav1.ListOptions{})
		if err != nil {
			return err
		}

		deploymentsUnitResourceInfo, err := processresouce[T](egctx, *deployments, resourcetype, processwdparams)
		if err != nil {
			return err
		}
		mu.Lock()
		unitresourceinfolist = append(unitresourceinfolist, deploymentsUnitResourceInfo...)
		mu.Unlock()
		return nil

	})
	eg.Go(func() error {

		statefulsets, err := clientset.AppsV1().StatefulSets(namespace).List(egctx, metav1.ListOptions{})
		if err != nil {
			return err
		}
		statefulsetsUnitResourceInfo, err := processresouce[T](egctx, *statefulsets, resourcetype, processwdparams)
		if err != nil {
			return err
		}
		mu.Lock()
		unitresourceinfolist = append(unitresourceinfolist, statefulsetsUnitResourceInfo...)
		mu.Unlock()
		return nil
	})

	eg.Go(func() error {
		daemonsets, err := clientset.AppsV1().DaemonSets(namespace).List(egctx, metav1.ListOptions{})
		if err != nil {
			return err
		}
		daemonsetsUnitResourceInfo, err := processresouce[T](egctx, *daemonsets, resourcetype, processwdparams)
		if err != nil {
			return err
		}
		mu.Lock()
		unitresourceinfolist = append(unitresourceinfolist, daemonsetsUnitResourceInfo...)
		mu.Unlock()
		return nil
	})
	err := eg.Wait()
	if err != nil {
		return nil, err
	}

	if len(unitresourceinfolist) == 0 {
		return nil, err
	}
	return unitresourceinfolist, nil

}

func QueryNamespaceWorkloadResouce[T ResourceInfo](ctx context.Context, clientset *kubernetes.Clientset, prometheusapi v1.API, clusterctx string, namespace string, workloadname string, resourcetype string) (UnitResourceInfo[T], error) {

	workload, err := GetWorkload(clientset, namespace, workloadname, ctx)
	if err != nil {
		return UnitResourceInfo[T]{}, err
	}
	processwdparams := ProcessWorkloadParams{
		PrometheusApi: prometheusapi,
		ClusterCtx:    clusterctx,
		Clientset:     clientset,
		Ctx:           ctx,
		WorkLoad:      workload,
		Namespace:     namespace,
	}
	unitresourceinfo, err := processWorkloadResource(processwdparams, resourcetype)
	if err != nil {
		return UnitResourceInfo[T]{}, err
	}
	typedUnitResourceInfo, ok := unitresourceinfo.(UnitResourceInfo[T])
	if !ok {
		return UnitResourceInfo[T]{}, fmt.Errorf("unexpected type for unit resource info: %T", unitresourceinfo)
	}
	return typedUnitResourceInfo, nil
}

// 这里处理不同的负载，包括deployment,statefulset和daemonset
func processresouce[T ResourceInfo, WL any](nsegctx context.Context, wl WL, resourcetype string, wd ProcessWorkloadParams) ([]UnitResourceInfo[T], error) {
	eg, egctx := errgroup.WithContext(nsegctx)
	eg.SetLimit(concurrentlimit)
	unitresourceinfolist := make([]UnitResourceInfo[T], 0)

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
		return nil, fmt.Errorf("unsupported workload list type: %T", v)
	}

	for _, item := range items {
		item := item
		eg.Go(func() error {
			var itemName string
			switch t := item.(type) {
			case *k8sv1.Deployment:
				itemName = t.Name
			case *k8sv1.StatefulSet:
				itemName = t.Name
			case *k8sv1.DaemonSet:
				itemName = t.Name
			default:
				return fmt.Errorf("unsupported workload type in function processresouce: %T", item)
			}
			typedunitresinfo, err := QueryNamespaceWorkloadResouce[T](egctx, wd.Clientset, wd.PrometheusApi, wd.ClusterCtx, wd.Namespace, itemName, resourcetype)
			if err != nil {
				return err
			}
			// unitresourceinfo, err := processWorkloadResource(ProcessWorkloadParams{
			// 	PrometheusApi: wd.PrometheusApi,
			// 	ClusterCtx:    wd.ClusterCtx,
			// 	Clientset:     wd.Clientset,
			// 	Ctx:           egctx,
			// 	WorkLoad:      item,
			// 	Namespace:     wd.Namespace,
			// }, resourcetype)
			// if err != nil {
			// 	return err
			// }

			// typedUnitResourceInfo, ok := unitresourceinfo.(UnitResourceInfo[T])
			// if !ok {
			// 	return fmt.Errorf("unexpected type for unit resource info: %T", unitresourceinfo)
			// }
			prmu.Lock()
			unitresourceinfolist = append(unitresourceinfolist, typedunitresinfo)
			defer prmu.Unlock()
			return nil
		})
	}
	err := eg.Wait()
	if err != nil {
		return unitresourceinfolist, err
	}

	return unitresourceinfolist, nil
}

// 获取单个负载的资源信息，按类型处理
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

func GetWorkload(clientset *kubernetes.Clientset, namespace string, workload string, ctx context.Context) (interface{}, error) {
	deployment, err := clientset.AppsV1().Deployments(namespace).Get(ctx, workload, metav1.GetOptions{})
	if err != nil {
		// if the error is not found, return nil
		if k8sapierrors.IsNotFound(err) {
			// maybe it's statefulset
			statefulset, err := clientset.AppsV1().StatefulSets(namespace).Get(ctx, workload, metav1.GetOptions{})
			if err != nil {
				// if the error is not found, return nil
				if k8sapierrors.IsNotFound(err) {
					// maybe it's daemonset
					daemonset, err := clientset.AppsV1().DaemonSets(namespace).Get(ctx, workload, metav1.GetOptions{})
					if err != nil {
						return nil, err
					}
					return *daemonset, nil
				}
				return nil, err
			}
			return *statefulset, nil
		}
	}
	return *deployment, nil
}

type WithoutMemoryLimitK8s struct {
	Namespace     string `csv:"namespace"`
	WorkloadType  string `csv:"workloadtype"`
	WorkloadName  string `csv:"workloadname"`
	ContainerName string `csv:"containername"`
}

func GetSuggestResourceByFile[T ResourceInfo](ctx context.Context, clientset *kubernetes.Clientset, prometheusapi v1.API, clusterctx string, file string, resourcetype string) ([]UnitResourceInfo[T], error) {
	clientsFile, err := os.OpenFile(file, os.O_RDWR|os.O_CREATE, os.ModePerm)
	if err != nil {
		return nil, err
	}
	defer clientsFile.Close()

	workloads := []*WithoutMemoryLimitK8s{}

	if err := gocsv.UnmarshalFile(clientsFile, &workloads); err != nil { // Load clients from file
		return nil, err
	}
	//processworkloads := make([]interface{}, 0)

	UnitResourceInfoList := make([]UnitResourceInfo[T], 0)
	// get the workload resource info
	eg, egctx := errgroup.WithContext(context.Background())
	eg.SetLimit(concurrentlimit)
	mu := &sync.Mutex{}

	for _, workload := range workloads {
		foundworkload, err := GetWorkload(clientset, workload.Namespace, workload.WorkloadName, ctx)
		if err != nil {
			return nil, err
		}
		eg.Go(func() error {
			unitresinfo, err := processWorkloadResource(ProcessWorkloadParams{
				PrometheusApi: prometheusapi,
				ClusterCtx:    clusterctx,
				Clientset:     clientset,
				Ctx:           egctx,
				WorkLoad:      foundworkload,
				Namespace:     workload.Namespace,
			}, resourcetype)
			if err != nil {
				return err
			}
			typedUnitResourceInfo, ok := unitresinfo.(UnitResourceInfo[T])
			if !ok {
				return fmt.Errorf("unexpected type for unit resource info: %T", unitresinfo)
			}
			mu.Lock()
			UnitResourceInfoList = append(UnitResourceInfoList, typedUnitResourceInfo)
			mu.Unlock()
			return nil
		})
	}
	err = eg.Wait()
	if err != nil {
		return nil, err
	}
	return UnitResourceInfoList, nil
}
