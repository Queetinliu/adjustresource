package pkg

import (
	"context"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
	

	prometheusv1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"

	"github.com/rs/zerolog/log"
	"golang.org/x/sync/errgroup"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	k8sv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	apimachinery_labels "k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/kubernetes"
)

const concurrentlimit = 5

const DCE4MetricsKeepingDays = 15
const TCSMetricsKeepingDays = 30

// 这里使用指针，否则podmemoryinfo会被复制，导致数据不对
func (containermeminfo *ContainerMemoryResourceInfo) GetRequest() resource.Quantity {
	return containermeminfo.Request
}

func (containermeminfo *ContainerMemoryResourceInfo) GetLimit() resource.Quantity {
	return containermeminfo.Limit
}
func (containermeminfo *ContainerMemoryResourceInfo) GetUsage() float64 {
	return containermeminfo.Usage
}
func (containermeminfo *ContainerMemoryResourceInfo) SetUsage(usage float64) {
	containermeminfo.Usage = usage
}

func (containercpuinfo *ContainerCpuResourceInfo) GetRequest() resource.Quantity {
	return containercpuinfo.Request
}
func (containercpuinfo *ContainerCpuResourceInfo) GetLimit() resource.Quantity {
	return containercpuinfo.Limit
}
func (containercpuinfo *ContainerCpuResourceInfo) GetUsage() float64 {
	return containercpuinfo.Usage
}
func (containercpuinfo *ContainerCpuResourceInfo) SetUsage(usage float64) {
	containercpuinfo.Usage = usage
}

func (podcpuquery *PodCpuQuery) GetPodResourceInfo(clusterctx string, pod corev1.Pod, namespace string, v1api prometheusv1.API, ctx context.Context, runningdays int) (PodResourceInfo[*ContainerCpuResourceInfo], error) {
	return podcpuquery.PodResourceQuery.GetPodResourceInfo(clusterctx, pod, namespace, v1api, ctx, runningdays)
}

/*
// NewPodCpuQuery creates a new PodCpuQuery.
func NewPodCpuQuery() *PodCpuQuery {
	return &PodCpuQuery{
		PodResourceQuery: PodResourceQuery[*ContainerCpuResourceInfo]{
			QueryTemplate: "container_cpu_usage_seconds_total{container='%s',pod='%s', container!='POD',image!='',namespace='%s'}",
			IsRate:        true,
			ResourceType:  "cpu", // Set ResourceType to "cpu"
		},
	}
}
*/

func PodCpuQueryNew() *PodCpuQuery {
	return &PodCpuQuery{
		PodResourceQuery: PodResourceQuery[*ContainerCpuResourceInfo]{
			QueryTemplate: "container_cpu_usage_seconds_total{container='%s',pod='%s',namespace='%s'}",
			IsRate:        true,
			ResourceType:  "cpu", // Set ResourceType to "cpu"
		},
	}
}

func (podmemquery *PodMemoryQuery) GetPodResourceInfo(clusterctx string, pod corev1.Pod, namespace string, v1api prometheusv1.API, ctx context.Context, runningdays int) (PodResourceInfo[*ContainerMemoryResourceInfo], error) {
	return podmemquery.PodResourceQuery.GetPodResourceInfo(clusterctx, pod, namespace, v1api, ctx, runningdays)
}

/*
// NewPodMemoryQuery creates a new PodMemoryQuery.
func NewPodMemoryQuery() *PodMemoryQuery {
	return &PodMemoryQuery{
		PodResourceQuery: PodResourceQuery[*ContainerMemoryResourceInfo]{
			QueryTemplate: "container_memory_working_set_bytes{container='%s',pod='%s', container!='POD',image!='',namespace='%s'}",
			IsRate:        false,
			ResourceType:  "memory", // Set ResourceType to "memory"
		},
	}
}
*/

func PodMemoryQueryNew() *PodMemoryQuery {
	return &PodMemoryQuery{
		PodResourceQuery: PodResourceQuery[*ContainerMemoryResourceInfo]{
			QueryTemplate: "container_memory_working_set_bytes{container='%s',pod='%s',namespace='%s'}",
			IsRate:        false,
			ResourceType:  "memory", // Set ResourceType to "memory"
		},
	}
}

// 获取容器资源的最大使用量
func (unitinfo *UnitResourceInfo[T]) GetContainerMaxUsage(podresinfomap map[string]PodResourceInfo[T]) {
	containerMaxResourceUsage := make(map[string]float64)
	for _, podResourceInfo := range podresinfomap {
		for containerName, containerInfo := range podResourceInfo.ContainerInfoLists {
			containerMaxResourceUsage[containerName] = math.Max(containerInfo.GetUsage(), containerMaxResourceUsage[containerName])
		}
	}
	for containername, maxusage := range containerMaxResourceUsage {
		switch any(unitinfo).(type) {
		case *UnitResourceInfo[*ContainerCpuResourceInfo]:
			log.Debug().Msgf("in namepsace %s in workload name is %s,type is %s in the container %s max average cpu usage is %f", unitinfo.Namespace, unitinfo.Name, unitinfo.Type, containername, maxusage)
		case *UnitResourceInfo[*ContainerMemoryResourceInfo]:
			log.Debug().Msgf("in namepsace %s in workload name is %s,type is %s in the container %s max maximum memory  usage is %f", unitinfo.Namespace, unitinfo.Name, unitinfo.Type, containername, maxusage)
		}
	}
	unitinfo.ContainerMaxResourceUsage = containerMaxResourceUsage
}

func (unitcpuinfo *UnitCpuResourceInfo) GetContainerMaxUsage(podresinfomap map[string]PodResourceInfo[*ContainerCpuResourceInfo]) {
	unitcpuinfo.UnitResourceInfo.GetContainerMaxUsage(podresinfomap)
}
func (unitmeminfo *UnitMemoryResourceInfo) GetContainerMaxUsage(podresinfomap map[string]PodResourceInfo[*ContainerMemoryResourceInfo]) {
	unitmeminfo.UnitResourceInfo.GetContainerMaxUsage(podresinfomap)
}

// 获取pod资源信息
func (podResource *PodResourceQuery[T]) GetPodResourceInfo(clusterctx string, pod corev1.Pod, namespace string, v1api prometheusv1.API, ctx context.Context, runningdays int) (PodResourceInfo[T], error) {
	egContainer, egCtxContainer := errgroup.WithContext(ctx)
	egContainer.SetLimit(concurrentlimit)

	containerInfoMap := make(map[string]T)
	// 为了并发安全，使用sync.Map来存储容器的资源信息，等所有goroutine完成后再将sync.Map中的数据存储到containerInfoMap中
	var containerInfoSyncMap sync.Map

	for _, container := range pod.Spec.Containers {
		egContainer.Go(func() error {
			var containerInfo T
			var ok bool
			switch podResource.ResourceType { // Use ResourceType to determine the type
			// 获取容器的request和limit信息，并转换为T类型
			case "cpu":
				cpuInfo := &ContainerCpuResourceInfo{}
				cpuInfo.Request = container.Resources.Requests.Cpu().DeepCopy()
				cpuInfo.Limit = container.Resources.Limits.Cpu().DeepCopy()
				// 这里使用any进行类型转换，因为T是一个泛型类型，编译器无法确定它的具体类型，因此需要先转换为any类型，然后再断言为T类型
				containerInfo, ok = any(cpuInfo).(T)
				if !ok {
					return fmt.Errorf("failed to convert ContainerCpuResourceInfo to T")
				}
				log.Debug().Msgf("in namepsace %s the pod %s container %s cpu request is %f and cpu limit is %f", namespace, pod.Name, container.Name, cpuInfo.Request.AsApproximateFloat64(), cpuInfo.Limit.AsApproximateFloat64())

			case "memory":
				memInfo := &ContainerMemoryResourceInfo{}
				memInfo.Request = container.Resources.Requests.Memory().DeepCopy()
				memInfo.Limit = container.Resources.Limits.Memory().DeepCopy()
				containerInfo, ok = any(memInfo).(T)
				if !ok {
					return fmt.Errorf("failed to convert ContainerMemoryResourceInfo to T")
				}
				log.Debug().Msgf("in namepsace %s the pod %s container %s memory request is %f and memory limit is %f", namespace, pod.Name, container.Name, memInfo.Request.AsApproximateFloat64(), memInfo.Limit.AsApproximateFloat64())
			default:
				return fmt.Errorf("unsupported resource type: %s", podResource.ResourceType)
			}
			// 上面的语句通过类型转换，实际获取了container的request和limit信息，并存储在containerInfo中
			// 根据cpu和memory,分别调用不同的prometheus查询语句，获取使用量，并设置到containerInfo中
			// cpu是平均使用率，memory是最大使用量
			query := fmt.Sprintf(podResource.QueryTemplate, container.Name, pod.Name, namespace)
			if podResource.IsRate {
				query = fmt.Sprintf("avg_over_time(rate(%s[5m])[%dd:5m])", query, runningdays)
			} else {
				query = fmt.Sprintf("max(max_over_time(%s[%dd:1m]))", query, runningdays)
			}
			var usage model.SampleValue
			var queryerr error
			if strings.Contains(clusterctx, "tcs") {
				usage, queryerr = Querytcs(clusterctx, query, time.Now().Format(time.RFC3339))
			} else {
				usage, queryerr = Query(v1api, egCtxContainer, query)
			}
			if queryerr != nil {
				return queryerr
			}
			if usage != model.ZeroSample.Value {
				switch podResource.ResourceType {
				case "cpu":
					log.Debug().Msgf("in namespace %s pod %s container %s average cpu usage is %f", namespace, pod.Name, container.Name, usage)
				case "memory":
					log.Debug().Msgf("in namespace %s pod %s container %s maximum memory usage is %f", namespace, pod.Name, container.Name, usage)
				}
				containerInfo.SetUsage(float64(usage))
				containerInfoSyncMap.Store(container.Name, containerInfo)
				//return nil
			} else {
				log.Debug().Msgf("for query %s the result is zero", query)
				//return fmt.Errorf("the query result is zero")
			}
			return nil
		})
	}

	err := egContainer.Wait()
	if err != nil {
		return podResource.PodResourceInfo, err
	}

	containerInfoSyncMap.Range(func(key, value interface{}) bool {
		containerInfoMap[key.(string)] = value.(T)
		return true
	})

	podResource.PodResourceInfo.ContainerInfoLists = containerInfoMap
	return podResource.PodResourceInfo, nil

}

// 获取某个负载下所有pod的资源信息
func GetPodsResourceInfo[T ResourceInfo, Q ResourceQuery[T]](wlparams ProcessWorkloadParams, pods *corev1.PodList, newQuery func() Q) (map[string]PodResourceInfo[T], error) {
	eg, egCtx := errgroup.WithContext(wlparams.Ctx)
	eg.SetLimit(concurrentlimit)

	podResourceInfoMap := make(map[string]PodResourceInfo[T])
	var podResourceInfoSyncMap sync.Map

	for _, pod := range pods.Items {
		eg.Go(func() error {
			runningDays := GetRunningDays(wlparams.ClusterCtx, pod)
			log.Debug().Msgf("in namespace %s pod %s running days is %d", wlparams.Namespace, pod.Name, runningDays)

			query := newQuery()
			resourceinfo, err := query.GetPodResourceInfo(wlparams.ClusterCtx, pod, wlparams.Namespace, wlparams.PrometheusApi, egCtx, runningDays)
			if err != nil {
				return err
			}
			podResourceInfoSyncMap.LoadOrStore(pod.Name, resourceinfo)
			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		return nil, err
	}

	podResourceInfoSyncMap.Range(func(key, value interface{}) bool {
		podResourceInfoMap[key.(string)] = value.(PodResourceInfo[T])
		return true
	})

	return podResourceInfoMap, nil
}

func GetRunningDays(clusterctx string, pod corev1.Pod) int {
	var startTime time.Time
	var daysRunning int
	currentTime := time.Now().UTC()
	if pod.Status.StartTime != nil {
		startTime = pod.Status.StartTime.Time
		daysRunning = int(currentTime.Sub(startTime).Hours() / 24)
		switch {
		case daysRunning <= 1:
			daysRunning = 1
		// case daysRunning <= 15:
		// 	daysRunning = daysRunning
		case daysRunning < 30:
			if strings.Contains(clusterctx, "dce") {
				daysRunning = DCE4MetricsKeepingDays
			}
		case daysRunning >= 30:
			if strings.Contains(clusterctx, "tcs") {
				daysRunning = TCSMetricsKeepingDays
			} else {
				daysRunning = DCE4MetricsKeepingDays
			}
		}
	} else {
		log.Info().Msgf("in cluster %s the pod %s's starttime is null,please check it", clusterctx, pod.Name)
		return 0
	}
	return daysRunning
}

// 根据提供的请求公式向prometheus查询资源使用量，获取结果
func Query(v1api prometheusv1.API, ctx context.Context, query string) (model.SampleValue, error) {
	result, warnings, err := v1api.Query(ctx, query, time.Now())
	if err != nil {
		return model.ZeroSample.Value, err
	}
	if len(warnings) > 0 {
		log.Info().Msgf("query with warning:%v", warnings)
	}
	resultVector, ok := result.(model.Vector)
	if !ok {
		return model.ZeroSample.Value, fmt.Errorf("querycpuresult is not a vector")
	}
	// 有些会请求不到值，因此必须在这里进行判断，否则会panic
	if len(resultVector) != 0 {
		return resultVector[0].Value, nil
	}
	return model.ZeroSample.Value, nil
}

//  处理单个负载，获取其资源情况，包括pod中容器的request、limit和usage等信息，并计算出资源浪费情况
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

// 获取真正的pod列表，过滤掉非Running状态的pod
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

// 处理负载的cpu
func processWorkloadCpu(wlparams ProcessWorkloadParams) (UnitCpuResourceInfo, error) {
	unitResourceInfo, err := processWorkload(wlparams, func() ResourceQuery[*ContainerCpuResourceInfo] { return PodCpuQueryNew() })
	if err != nil {
		return UnitCpuResourceInfo{}, err
	}
	return UnitCpuResourceInfo{UnitResourceInfo: unitResourceInfo}, nil
}

// 处理负载的memory
func processWorkloadMemory(wlparams ProcessWorkloadParams) (UnitMemoryResourceInfo, error) {
	unitResourceInfo, err := processWorkload(wlparams, func() ResourceQuery[*ContainerMemoryResourceInfo] { return PodMemoryQueryNew() })
	if err != nil {
		return UnitMemoryResourceInfo{}, err
	}
	return UnitMemoryResourceInfo{UnitResourceInfo: unitResourceInfo}, nil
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