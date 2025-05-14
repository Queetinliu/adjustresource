package pkg

import (
	"context"
	"fmt"
	"slices"
	"sync"

	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/rs/zerolog/log"
	"golang.org/x/sync/errgroup"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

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
		nseg.Go(func() error {
			// exclude some namespaces
			if slices.Contains(excludenamespaces, ns) {
				return nil
			}
			var namespaceresourceinfo NamespaceResourceInfo[T]
			namespaceresourceinfo.NamespaceName = ns
			unitresourcemap := make(map[string]UnitResourceInfo[T])

			// Process Deployments and StatefulSets
			deployments, err := clientset.AppsV1().Deployments(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			//deploymentsInterface := make([]interface{}, len(deployments.Items))
			for _, item := range deployments.Items {
				//deploymentsInterface[i] = item
				unitresourceinfo, err := processWorkloadResource(v1api, clientset, nsegctx, item, ns, resourcetype)
				if err != nil {
					return err
				}
				typedUnitResourceInfo, ok := unitresourceinfo.(UnitResourceInfo[T])
				if !ok {
					return fmt.Errorf("unexpected type for unit resource info: %T,expected %T", unitresourceinfo, *new(UnitResourceInfo[T]))

				}
				// maybe the item is the same in different namespace,so we use ns to ensure it's unique
				unitresourcemap[fmt.Sprintf("%s-%s", ns, item.Name)] = typedUnitResourceInfo
				unitresourceinfolist = append(unitresourceinfolist, typedUnitResourceInfo)
				//unitresourceinfolist = append(unitresourceinfolist, typedUnitResourceInfo)
			}

			statefulsets, err := clientset.AppsV1().StatefulSets(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			//statefulsetsInterface := make([]interface{}, len(statefulsets.Items))
			for _, item := range statefulsets.Items {
				//statefulsetsInterface[i] = item
				unitresourceinfo, err := processWorkloadResource(v1api, clientset, nsegctx, item, ns, resourcetype)
				if err != nil {
					return err
				}

				typedUnitResourceInfo, ok := unitresourceinfo.(UnitResourceInfo[T])
				if !ok {
					return fmt.Errorf("unexpected type for unit resource info: %T", unitresourceinfo)
				}
				unitresourcemap[fmt.Sprintf("%s-%s", ns, item.Name)] = typedUnitResourceInfo
				unitresourceinfolist = append(unitresourceinfolist, typedUnitResourceInfo)
			}
			daemonsets, err := clientset.AppsV1().DaemonSets(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			//daemonsetsInterface := make([]interface{}, len(daemonsets.Items))
			for _, item := range daemonsets.Items {
				//daemonsetsInterface[i] = item
				unitresourceinfo, err := processWorkloadResource(v1api, clientset, nsegctx, item, ns, resourcetype)
				if err != nil {
					return err
				}
				typedUnitResourceInfo, ok := unitresourceinfo.(UnitResourceInfo[T])
				if !ok {
					return fmt.Errorf("unexpected type for unit resource info: %T", unitresourceinfo)
				}
				unitresourcemap[fmt.Sprintf("%s-%s", ns, item.Name)] = typedUnitResourceInfo
				unitresourceinfolist = append(unitresourceinfolist, typedUnitResourceInfo)
			}
			namespaceresourceinfo.UnitResourceInfoLists = unitresourcemap
			log.Debug().Msgf("the namespaceresourceinfo is %#v", namespaceresourceinfo)
			nsmu.Lock()

			namespaceresourceinfolist = append(namespaceresourceinfolist, namespaceresourceinfo)
			nsmu.Unlock()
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
		cpuResourceInfo, err := processWorkloadCpu(v1api, clientset, ctx, workload, ns)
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
		return processWorkloadMemory(v1api, clientset, ctx, workload, ns)
	default:
		return nil, fmt.Errorf("unsupported resource type: %s", resourcetype)
	}
}
