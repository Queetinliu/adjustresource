package pkg

import (
	"context"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	appsv1 "k8s.io/api/apps/v1"
)

func GetDeploymentContainerCpuRequestAndLimit(clientset *kubernetes.Clientset, deployment appsv1.Deployment, namespace string) (map[string]ContainerCpuReqLimit, error) {
	// from the deployment, get the pods
	var containercpureqlimitmap = make(map[string]ContainerCpuReqLimit)
	pods, err := clientset.CoreV1().Pods(namespace).List(context.TODO(), metav1.ListOptions{LabelSelector: fmt.Sprintf("app=%s", deployment.Name)})
	if err != nil {
		return containercpureqlimitmap, err
	}
	// from the pods, get the containers
	for _, pod := range pods.Items {
		containers := pod.Spec.Containers
		for _, container := range containers {
			containercpureqlimitmap[container.Name] = ContainerCpuReqLimit{
				RequestCpu: container.Resources.Requests.Cpu(),
				LimitCpu:   container.Resources.Limits.Cpu(),
			}

		}
		break
	}
	return containercpureqlimitmap, nil
}

func GetStatefulSetContainerCpuRequestAndLimit(clientset *kubernetes.Clientset, statefulset appsv1.StatefulSet, namespace string) (map[string]ContainerCpuReqLimit, error) {
	// from the statefulset, get the pods
	var containercpureqlimitmap = make(map[string]ContainerCpuReqLimit)
	pods, err := clientset.CoreV1().Pods(namespace).List(context.TODO(), metav1.ListOptions{LabelSelector: fmt.Sprintf("app=%s", statefulset.Name)})
	if err != nil {
		return containercpureqlimitmap, err
	}
	// from the pods, get the containers
	//var concpuresourceinfolist = make([]ContainerCpuResourceInfo, 0)
	for _, pod := range pods.Items {
		containers := pod.Spec.Containers
		for _, container := range containers {
			containercpureqlimitmap[container.Name] = ContainerCpuReqLimit{
				RequestCpu: container.Resources.Requests.Cpu(),
				LimitCpu:   container.Resources.Limits.Cpu(),
			}
		}
		break
	}
	return containercpureqlimitmap, nil
}
