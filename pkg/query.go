package pkg

import (
	"context"
	"fmt"

	"github.com/prometheus/client_golang/api"
	"github.com/prometheus/client_golang/api/prometheus/v1"

	k8sv1 "k8s.io/api/apps/v1"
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

func processWorkload[T ResourceInfo](v1api v1.API, clientset *kubernetes.Clientset, ctx context.Context, workload interface{}, ns string)  (UnitResourceInfo[T],error) {
     unitresourceinfo := UnitResourceInfo[ResourceInfo]{}
	 switch w := workload.(type) {
	case k8sv1.Deployment:
		name = w.Name
		for key,value := range w. {

		selector = fmt.Sprintf("app=%s", w.Name)
	case k8sv1.StatefulSet:
		name = w.Name
		selector = fmt.Sprintf("app=%s", w.Name)
	default:
		log.Debug().Msgf("the workload type is %s", w)
		return fmt.Errorf("unsupported workload type")
	}

}