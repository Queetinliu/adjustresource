package pkg

import (
	"context"

	"github.com/prometheus/client_golang/api/prometheus/v1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/client-go/kubernetes"
)

type WorkLoad struct {
	Type      string
	Name      string
	Namespace string
}

type WorkLoadList interface {
	appsv1.DeploymentList | appsv1.StatefulSetList | appsv1.DaemonSetList
}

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

// ContainerCpuResourceInfo represents the CPU resource information for a container.
// 这里即使用了嵌套结构体，又使用了泛型。这里ContainerCpuResourceinfo必须满足ResourceInfo约束，
// 也就是要实现那些方法
// 因为使用的receiver pointer实现的，因此这里必须使用*
type ContainerCpuResourceInfo struct {
	ContainerResourceInfo[*ContainerCpuResourceInfo]
}

// PodResourceInfo represents the resource information for a pod.
type PodResourceInfo[T ResourceInfo] struct {
	ContainerInfoLists map[string]T // map container with its resource

}

// ResourceQuery represents a query for a specific resource.
type ResourceQuery[T ResourceInfo] interface {
	// 获取单个pod资源信息，实际就是pod中容器的资源信息，包括request、limit和usage
	GetPodResourceInfo(clusterctx string, pod corev1.Pod, namespace string, v1api v1.API, ctx context.Context, runningdays int) (PodResourceInfo[T], error)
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

// PodMemoryInfo represents the memory resource information for a pod.
type PodMemoryInfo struct {
	PodResourceInfo[*ContainerMemoryResourceInfo]
}

// PodMemoryQuery represents a query for memory resources.
type PodMemoryQuery struct {
	PodResourceQuery[*ContainerMemoryResourceInfo]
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

type ResourceByNameSpace[T ResourceInfo] struct {
	//Filename         string
	ResourceInfoList []NamespaceResourceInfo[T]
}

type CpuByNameSpace struct {
	ResourceByNameSpace[*ContainerCpuResourceInfo]
}

type MemoryByNameSpace struct {
	ResourceByNameSpace[*ContainerMemoryResourceInfo]
}

// type ResourceByUnit[T ResourceInfo] struct {
// 	//Filename         string
// 	ResourceInfoList []UnitResourceInfo[T]
// }

// type CpuByUnit struct {
// 	ResourceByUnit[*ContainerCpuResourceInfo]
// }

// type MemoryByUnit struct {
// 	ResourceByUnit[*ContainerMemoryResourceInfo]
// }

type WriteExceler[T ResourceInfo] interface {
	WriteExcel() error
}

type ProcessWorkloadParams struct {
	PrometheusApi v1.API
	ClusterCtx    string
	Clientset     *kubernetes.Clientset
	Ctx           context.Context
	WorkLoad      interface{}
	Namespace     string
}
