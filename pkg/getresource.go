package pkg

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
	"github.com/rs/zerolog/log"
	"golang.org/x/sync/errgroup"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/client-go/kubernetes"
)

const concurrentlimit = 10

// ResourceInfo represents the resource information for a container.
type ResourceInfo interface {
	GetRequest() resource.Quantity
	GetLimit() resource.Quantity
	GetUsage() float64
	SetUsage(usage float64)
}

// 因为有setusage方法，后面必须使用receiver pointer实现接口，否则就是unused field write,struct体就是空。

// ContainerResourceInfo is a generic container resource info.
//
//	这里使用接口作为泛型的类型约束.
type ContainerResourceInfo[T ResourceInfo] struct {
	Request resource.Quantity
	Limit   resource.Quantity
	Usage   float64
}

// ContainerMemoryResourceInfo represents the memory resource information for a container.
type ContainerMemoryResourceInfo struct {
	ContainerResourceInfo[*ContainerMemoryResourceInfo]
}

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

// ContainerCpuResourceInfo represents the CPU resource information for a container.
// 这里即使用了嵌套结构体，又使用了泛型。这里ContainerCpuResourceinfo必须满足ResourceInfo约束，
// 也就是要实现那些方法
// 因为使用的receiver pointer实现的，因此这里必须使用*
type ContainerCpuResourceInfo struct {
	ContainerResourceInfo[*ContainerCpuResourceInfo]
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

// PodResourceInfo represents the resource information for a pod.
type PodResourceInfo[T ResourceInfo] struct {
	ContainerInfoLists map[string]T // map container with its resource

}

// ResourceQuery represents a query for a specific resource.
type ResourceQuery[T ResourceInfo] interface {
	GetPodResourceInfo(pod corev1.Pod, namespace string, v1api v1.API, ctx context.Context, runningdays int) (PodResourceInfo[T], error)
	//GetPodResourceInfo() PodResourceInfo[T]
}

// PodResourceQuery is a generic struct for querying pod resources.
type PodResourceQuery[T ResourceInfo] struct {
	PodResourceInfo PodResourceInfo[T]
	QueryTemplate   string
	IsRate          bool
	ResourceType    string // Add ResourceType field
}

// PodCpuInfo represents the CPU resource information for a pod.
type PodCpuInfo struct {
	PodResourceInfo[*ContainerCpuResourceInfo]
}

// PodCpuQuery represents a query for CPU resources.
type PodCpuQuery struct {
	PodResourceQuery[*ContainerCpuResourceInfo]
}

func (podcpuquery *PodCpuQuery) GetPodResourceInfo(pod corev1.Pod, namespace string, v1api v1.API, ctx context.Context, runningdays int) (PodResourceInfo[*ContainerCpuResourceInfo], error) {
	return podcpuquery.PodResourceQuery.GetPodResourceInfo(pod, namespace, v1api, ctx, runningdays)
}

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

// PodMemoryInfo represents the memory resource information for a pod.
type PodMemoryInfo struct {
	PodResourceInfo[*ContainerMemoryResourceInfo]
}

// PodMemoryQuery represents a query for memory resources.
type PodMemoryQuery struct {
	PodResourceQuery[*ContainerMemoryResourceInfo]
}

func (podmemquery *PodMemoryQuery) GetPodResourceInfo(pod corev1.Pod, namespace string, v1api v1.API, ctx context.Context, runningdays int) (PodResourceInfo[*ContainerMemoryResourceInfo], error) {
	return podmemquery.PodResourceQuery.GetPodResourceInfo(pod, namespace, v1api, ctx, runningdays)
}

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

type UnitResourceInfo[T ResourceInfo] struct {
	WorkLoad
	PodResourceInfoLists      map[string]PodResourceInfo[T] // map pod with its resource
	ContainerMaxResourceUsage map[string]float64
	Wasted                    float64
}
type UnitCpuResourceInfo struct {
	UnitResourceInfo[*ContainerCpuResourceInfo]
}
type UnitMemoryResourceInfo struct {
	UnitResourceInfo[*ContainerMemoryResourceInfo]
}
type NamespaceResourceInfo[T ResourceInfo] struct {
	NamespaceName         string
	UnitResourceInfoLists map[string]UnitResourceInfo[T] // map unit with its resource
}
type NamespaceCpuResourceInfo struct {
	NamespaceResourceInfo[*ContainerCpuResourceInfo]
}
type NamespaceMemoryResourceInfo struct {
	NamespaceResourceInfo[*ContainerMemoryResourceInfo]
}

type GetMaxUsage[T ResourceInfo] interface {
	GetContainerMaxUsage(map[string]PodResourceInfo[T])
}

func (unitinfo *UnitResourceInfo[T]) GetContainerMaxUsage(podresinfomap map[string]PodResourceInfo[T]) {
	containerMaxResourceUsage := make(map[string]float64)
	for _, podResourceInfo := range podresinfomap {
		for containerName, containerInfo := range podResourceInfo.ContainerInfoLists {
			containerMaxResourceUsage[containerName] = math.Max(containerInfo.GetUsage(), containerMaxResourceUsage[containerName])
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

// GetPodMax retrieves the maximum resource usage for a pod's containers.
func (podResource *PodResourceQuery[T]) GetPodResourceInfo(pod corev1.Pod, namespace string, v1api v1.API, ctx context.Context, runningdays int) (PodResourceInfo[T], error) {
	egContainer, egCtxContainer := errgroup.WithContext(ctx)
	egContainer.SetLimit(concurrentlimit)

	containerInfoMap := make(map[string]T)
	var containerInfoSyncMap sync.Map

	for _, container := range pod.Spec.Containers {
		egContainer.Go(func() error {
			var containerInfo T
			var ok bool
			switch podResource.ResourceType { // Use ResourceType to determine the type
			case "cpu":
				cpuInfo := &ContainerCpuResourceInfo{}
				cpuInfo.Request = container.Resources.Requests.Cpu().DeepCopy()
				cpuInfo.Limit = container.Resources.Limits.Cpu().DeepCopy()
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
			//log.Debug().Msgf("the query template is %s", podResource.QueryTemplate)
			//log.Debug().Msgf("the container name is %s,pod name is %s,namespace is %s,runningdays is %d", container.Name, pod.Name, namespace, runningdays)
			query := fmt.Sprintf(podResource.QueryTemplate, container.Name, pod.Name, namespace)
			//log.Debug().Msgf("the before query is %s", query)
			if podResource.IsRate {
				query = fmt.Sprintf("avg_over_time(rate(%s[5m])[%dd:5m])", query, runningdays)
			} else {
				query = fmt.Sprintf("max(max_over_time(%s[%dd:1m]))", query, runningdays)
			}
			//log.Debug().Msgf("query is %s", query)
			usage, err := Query(v1api, egCtxContainer, query)
			if err != nil {
				return err
			}
			if usage != model.ZeroSample.Value {
				log.Debug().Msgf("in namespace %s pod %s container %s resource usage is %f", namespace, pod.Name, container.Name, usage)
				containerInfo.SetUsage(float64(usage))
				containerInfoSyncMap.Store(container.Name, containerInfo)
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

// GetPodsMaxContainerResourceUsage retrieves the maximum resource usage for all containers in a list of pods.

func GetPodsResourceInfo[T ResourceInfo, Q ResourceQuery[T]](v1api v1.API, clientset *kubernetes.Clientset, ctx context.Context, pods *corev1.PodList, namespace string, newQuery func() Q) (map[string]PodResourceInfo[T], error) {
	eg, egCtx := errgroup.WithContext(ctx)
	eg.SetLimit(concurrentlimit)

	podResourceInfoMap := make(map[string]PodResourceInfo[T])
	var podResourceInfoSyncMap sync.Map

	for _, pod := range pods.Items {
		eg.Go(func() error {
			runningDays := GetRunningDays(pod)
			log.Debug().Msgf("in namespace %s pod %s running days is %d", namespace, pod.Name, runningDays)

			query := newQuery()
			resourceinfo, err := query.GetPodResourceInfo(pod, namespace, v1api, egCtx, runningDays)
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

// GetPodsMaxContainerCpuUsage retrieves the maximum CPU usage for all containers in a list of pods.
func GetPodsMaxContainerCpuUsage(v1api v1.API, clientset *kubernetes.Clientset, ctx context.Context, pods *corev1.PodList, namespace string) (map[string]PodCpuInfo, error) {
	result, err := GetPodsResourceInfo(v1api, clientset, ctx, pods, namespace, func() *PodCpuQuery { return NewPodCpuQuery() })
	if err != nil {
		return nil, err
	}
	//log.Debug().Msgf("the query cpu result is %+v", result)
	cpuResult := make(map[string]PodCpuInfo)
	for k, v := range result {
		cpuResult[k] = PodCpuInfo{PodResourceInfo: v}
	}
	//log.Debug().Msgf("the cpu result is %+v", cpuResult)
	return cpuResult, nil
}

/*
// GetPodsMaxContainerMemoryUsage retrieves the maximum memory usage for all containers in a list of pods.
func GetPodsMaxContainerMemoryUsage(v1api v1.API, clientset *kubernetes.Clientset, ctx context.Context, pods *corev1.PodList, namespace string) (map[string]PodMemoryInfo, error) {
	result, err := GetPodsMaxContainerResourceUsage(v1api, clientset, ctx, pods, namespace, func() *PodMemoryQuery { return NewPodMemoryQuery() })
	if err != nil {
		return nil, err
	}
	log.Debug().Msgf("the query memory result is %+v", result)
	memoryResult := make(map[string]PodMemoryInfo)
	for k, v := range result {
		memoryResult[k] = PodMemoryInfo{PodResourceInfo: v}
	}
	return memoryResult, nil
}
*/
// GetRunningDays calculates the number of days a pod has been running.
func GetRunningDays(pod corev1.Pod) int {
	startTime := pod.Status.StartTime
	if startTime == nil {
		return 1
	}
	runningDuration := time.Since(startTime.Time)
	runningDays := int(runningDuration.Hours() / 24)
	if runningDays == 0 {
		runningDays = 1
	}
	return runningDays
}
