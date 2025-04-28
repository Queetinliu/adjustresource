package pkg

import (
	"context"
	"fmt"
	"math"
	"sync"

	"github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
	"github.com/rs/zerolog/log"
	"golang.org/x/sync/errgroup"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"
)

type PodMemoryQuery struct {
	PodMemoryInfo
}

// 这里使用指针，否则podmemoryinfo会被复制，导致数据不对
func (podmemory *PodMemoryQuery) GetPodMax(pod corev1.Pod, namespace string, v1api v1.API, ctx context.Context, runningdays int) error {
	//log.Debug().Msgf("in namespace %s pod %s running days is %d", namespace, pod.Name, runningdays)
	egcontainer, egctxcontainer := errgroup.WithContext(ctx)
	egcontainer.SetLimit(concurrentlimit)
	//podcpuinfomap := make(map[string]PodCpuInfo)
	containermemoryinfomap := make(map[string]ContainerMemoryResourceInfo)
	var containermemoryinfosyncmap sync.Map
	//result := make(map[string]interface{})

	//containermu := &sync.Mutex{}
	for _, container := range pod.Spec.Containers {
		egcontainer.Go(func() error {
			//querycpu := fmt.Sprintf("avg_over_time(rate(container_cpu_usage_seconds_total{container='%s',pod='%s', container!='POD',image!='',namespace='%s'}[5m])[%dd:5m])", container.Name, pod.Name, namespace, runningdays)
			querymemory := fmt.Sprintf("max(max_over_time(container_memory_working_set_bytes{container='%s',pod='%s', container!='POD',image!='',namespace='%s'}[%dd:1m]))", container.Name, pod.Name, namespace, runningdays)
			memoryUsage, err := Query(v1api, egctxcontainer, querymemory)
			if err != nil {
				return err
			}
			if memoryUsage != model.ZeroSample.Value {
				log.Debug().Msgf("in namespace %s pod %s container %s memory usage is %f", namespace, pod.Name, container.Name, memoryUsage)
				containermemoryinfosyncmap.LoadOrStore(container.Name, ContainerMemoryResourceInfo{
					RequestMemory: container.Resources.Requests.Memory(),
					LimitMemory:   container.Resources.Limits.Memory(),
					MemoryUsage:   memoryUsage,
				})
			}

			return nil
		})

	}
	err := egcontainer.Wait()
	if err != nil {
		return err
	}
	containermemoryinfosyncmap.Range(func(key, value interface{}) bool {
		containermemoryinfomap[key.(string)] = value.(ContainerMemoryResourceInfo)
		return true
	})
	podmemory.ContainerMemoryInfoLists = containermemoryinfomap
	return nil

	//podcpuinfo := PodMemoryInfo{
	//	ContainerMemoryInfoLists: containermemoryinfomap,
	//}
	//podcpuinfomap[pod.Name] = podcpuinfo
	//result[pod.Name] = podcpuinfo

	//return result,nil
}

func GetPodsMaxContainerMemoryUsage(v1api v1.API, clientset *kubernetes.Clientset, ctx context.Context, pods *corev1.PodList, namespace string) (map[string]PodMemoryInfo, error) {
	eg, egctx := errgroup.WithContext(ctx)
	eg.SetLimit(concurrentlimit)
	podmemoryinfomap := make(map[string]PodMemoryInfo)
	var podmemoryinfosyncmap sync.Map
	for _, pod := range pods.Items {
		// get containers in the pod
		eg.Go(func() error {
			runningdays := GetRunningDays(pod)
			log.Debug().Msgf("in namespace %s pod %s running days is %d", namespace, pod.Name, runningdays)
			podmemoryquery := &PodMemoryQuery{}
			err := podmemoryquery.GetPodMax(pod, namespace, v1api, egctx, runningdays)
			if err != nil {
				return err
			}
			podmemoryinfosyncmap.LoadOrStore(pod.Name, podmemoryquery.PodMemoryInfo)
			return nil
		})

	}

	if err := eg.Wait(); err != nil {
		return nil, err
	}
	podmemoryinfosyncmap.Range(func(key, value interface{}) bool {
		podmemoryinfomap[key.(string)] = value.(PodMemoryInfo)
		return true
	})
	containermaxmemoryusage := make(map[string]float64)
	for _, podmemoryinfo := range podmemoryinfomap {
		for containername, containercpuinfo := range podmemoryinfo.ContainerMemoryInfoLists {
			containermaxmemoryusage[containername] = math.Max(float64(containercpuinfo.MemoryUsage), float64(containermaxmemoryusage[containername]))
		}
	}
	for podname, podmemoryinfo := range podmemoryinfomap {
		podmemoryinfo.ContainerMaxMemoryUsageMap = containermaxmemoryusage
		podmemoryinfomap[podname] = podmemoryinfo
	}

	return podmemoryinfomap, nil
}
