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

func Querycpu(clientset *kubernetes.Clientset, clusterctx string, namespaces []string) ([]NamespaceCpuInfo, []WasteCpuInfoUnit, error) {
	ctx := context.Background()
	v1api, err := GetPrometheusAPi(clusterctx)
	if err != nil {
		return []NamespaceCpuInfo{}, []WasteCpuInfoUnit{}, err
	}
	var namespacecpuinfolist []NamespaceCpuInfo
	wastecpuinfounitlists := make([]WasteCpuInfoUnit, 0)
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
			var namespacecpuinfo NamespaceCpuInfo
			namespacecpuinfo.NamespaceName = ns

			// Process Deployments
			deployments, err := clientset.AppsV1().Deployments(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			deployCpuInfoList, deployWasteInfoList, err := processWorkloads(v1api, clientset, nsegctx, deployments.Items, ns, "deployment")
			if err != nil {
				return err
			}
			namespacecpuinfo.DeploymentCpuInfoLists = deployCpuInfoList
			wastecpuinfounitlists = append(wastecpuinfounitlists, deployWasteInfoList...)

			// Process StatefulSets
			statefulsets, err := clientset.AppsV1().StatefulSets(ns).List(nsegctx, metav1.ListOptions{})
			if err != nil {
				return err
			}
			statefulsetCpuInfoList, statefulsetWasteInfoList, err := processWorkloads(v1api, clientset, nsegctx, statefulsets.Items, ns, "statefulset")
			if err != nil {
				return err
			}
			statefulsetCpuInfoListTyped := make([]StateFulSetCpuInfo, len(statefulsetCpuInfoList))
			for i, item := range statefulsetCpuInfoList {
				typedItem, ok := item.(*StateFulSetCpuInfo)
				if !ok {
					return fmt.Errorf("unexpected type in statefulsetCpuInfoList")
				}
				statefulsetCpuInfoListTyped[i] = *typedItem
			}
			namespacecpuinfo.StateFulSetCpuInfoLists = statefulsetCpuInfoListTyped
			wastecpuinfounitlists = append(wastecpuinfounitlists, statefulsetWasteInfoList...)

			namespacecpuinfo.WastedCpu = CalcuateCpuWasteByNamespce(namespacecpuinfo)
			nsmu.Lock()
			namespacecpuinfolist = append(namespacecpuinfolist, namespacecpuinfo)
			nsmu.Unlock()
			return nil
		})

	}
	err = nseg.Wait()
	if err != nil {
		return []NamespaceCpuInfo{}, []WasteCpuInfoUnit{}, err
	}
	return namespacecpuinfolist, wastecpuinfounitlists, nil
}

// processWorkloads processes a list of deployments or statefulsets
func processWorkloads(v1api v1.API, clientset *kubernetes.Clientset, ctx context.Context, workloads []interface{}, ns string, workloadType string) ([]interface{}, []WasteCpuInfoUnit, error) {
	var cpuInfoList []interface{}
	var wasteInfoList []WasteCpuInfoUnit
	eg, egCtx := errgroup.WithContext(ctx)
	eg.SetLimit(concurrentlimit)
	mu := &sync.Mutex{}
	for _, workload := range workloads {
		workload := workload
		eg.Go(func() error {
			var name string
			var selector string
			switch w := workload.(type) {
			case *metav1.PartialObjectMetadata:
				name = w.Name
				selector = fmt.Sprintf("app=%s", w.Name)
			case metav1.Object:
				name = w.GetName()
				selector = fmt.Sprintf("app=%s", w.GetName())

			default:
				return fmt.Errorf("unsupported workload type")
			}

			var singleCpuInfo interface{}
			var podCpuInfoLists map[string]PodCpuInfo
			var err error
			switch workloadType {
			case "deployment":
				singleCpuInfo = &DeploymentCpuInfo{DeploymentName: name}
			case "statefulset":
				singleCpuInfo = &StateFulSetCpuInfo{StateFulSetName: name}
			}

			pods, err := clientset.CoreV1().Pods(ns).List(egCtx, metav1.ListOptions{LabelSelector: selector})
			if err != nil {
				return err
			}

			// if there is no pod in the deployment, skip it
			if len(pods.Items) == 0 {
				log.Debug().Msgf("in namespace %s %s %s has no pod", ns, workloadType, name)
				return nil
			}
			podCpuInfoLists, err = GetPodsMaxContainerCpuUsage(v1api, clientset, ctx, pods, ns)
			if err != nil {
				return err
			}

			switch c := singleCpuInfo.(type) {
			case *DeploymentCpuInfo:
				c.podCpuInfoLists = podCpuInfoLists
			case *StateFulSetCpuInfo:
				c.PodCpuInfoLists = podCpuInfoLists
			}

			logCpuUsage(ns, workloadType, name, podCpuInfoLists)
			mu.Lock()
			cpuInfoList = append(cpuInfoList, singleCpuInfo)
			wastecpuinfo := WasteCpuInfoUnit{NamespaceName: ns, SubjectName: name, PodCpuInfoLists: podCpuInfoLists}
			wastecpuinfo.WastedCpu = CalcuateCpuWasteByUnit(wastecpuinfo.PodCpuInfoLists)
			wasteInfoList = append(wasteInfoList, wastecpuinfo)
			mu.Unlock()
			return nil
		})
	}
	err := eg.Wait()
	if err != nil {
		return nil, nil, err
	}
	return cpuInfoList, wasteInfoList, nil
}
func logCpuUsage(ns string, workloadType string, name string, podCpuInfoLists map[string]PodCpuInfo) {
	for podname, podinfo := range podCpuInfoLists {
		for containername, containerinfo := range podinfo.ContainerInfoLists {
			log.Debug().Msgf("in namespace %s %s %s pod %s container %s cpu info is %+v", ns, workloadType, name, podname, containername, containerinfo)
			log.Debug().Msgf("in namespace %s %s %s pod %s waste cpu is %f", ns, workloadType, name, podname, CalcuateCpuWaste(containerinfo))
		}
	}
	for podname, podinfo := range podCpuInfoLists {
		for containername, maxcpuusage := range podinfo.ContainerMaxResourceUsage {
			log.Debug().Msgf("in namespace %s %s %s pod %s container %s the max cpu usage is %f", ns, workloadType, name, podname, containername, maxcpuusage)
		}
	}
}
