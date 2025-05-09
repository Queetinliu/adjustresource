package pkg

import (
	"context"
	"fmt"

	"github.com/prometheus/client_golang/api"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"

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
