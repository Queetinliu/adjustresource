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
	"k8s.io/client-go/kubernetes"
)

func GetPodsMaxContainerCpuUsageNew(v1api v1.API, clientset *kubernetes.Clientset, ctx context.Context, pods *corev1.PodList, namespace string) (map[string]PodCpuInfo, error) {
	eg, egctx := errgroup.WithContext(ctx)
	eg.SetLimit(concurrentlimit)
	podcpuinfomap := make(map[string]PodCpuInfo)
	var podcpuinfosyncmap sync.Map
	for _, pod := range pods.Items {
		// get containers in the pod
		eg.Go(func() error {
			runningdays := GetRunningDays(pod)
			log.Debug().Msgf("in namespace %s pod %s running days is %d", namespace, pod.Name, runningdays)
			podcpuquery := &PodCpuQuery{
			}
			err := podcpuquery.GetPodMax(pod, namespace, v1api, egctx, runningdays)
			if err != nil {
				return err
			}
			podcpuinfosyncmap.LoadOrStore(pod.Name, podcpuquery.PodCpuInfo)
			return nil
		})

	}

	if err := eg.Wait(); err != nil {
		return nil, err
	}
	podcpuinfosyncmap.Range(func(key, value interface{}) bool {
		podcpuinfomap[key.(string)] = value.(PodCpuInfo)
		return true
	})
	return podcpuinfomap, nil
}

func GetPodsMaxContainerCpuUsage(v1api v1.API, clientset *kubernetes.Clientset, ctx context.Context, pods *corev1.PodList, namespace string) (map[string]PodCpuInfo, error) {
	eg, egctx := errgroup.WithContext(ctx)
	eg.SetLimit(concurrentlimit)
	podcpuinfomap := make(map[string]PodCpuInfo)
	for _, pod := range pods.Items {
		// get containers in the pod
		eg.Go(func() error {
			runningdays := GetRunningDays(pod)
			log.Debug().Msgf("in namespace %s pod %s running days is %d", namespace, pod.Name, runningdays)
			containers := pod.Spec.Containers
			egcontainer, egctxcontainer := errgroup.WithContext(egctx)
			egcontainer.SetLimit(concurrentlimit)
			containercpuinfomap := make(map[string]ContainerCpuResourceInfo)
			//containermu := &sync.Mutex{}
			for _, container := range containers {
				egcontainer.Go(func() error {
					querycpu := fmt.Sprintf("avg_over_time(rate(container_cpu_usage_seconds_total{container='%s',pod='%s', container!='POD',image!='',namespace='%s'}[5m])[%dd:5m])", container.Name, pod.Name, namespace, runningdays)
					/*
						querycpuresult, querycpuwarnings, querycpuerr := v1api.Query(egctxcontainer, querycpu, time.Now())
						if querycpuerr != nil {
							return querycpuerr
							//fmt.Printf("query cpu with error:%v", querycpuerr)
						}
						if len(querycpuwarnings) > 0 {
							log.Info().Msgf("query cpu with warning:%v", querycpuwarnings)
						}
						// Print the pod's name, running time, and memory usage
						cpuresultVector, ok := querycpuresult.(model.Vector)
						if !ok {
							return fmt.Errorf("querycpuresult is not a vector")
						}
						// 有些会请求不到值，因此必须在这里进行判断，否则会panic
						if len(cpuresultVector) != 0 {
							cpuUsage := cpuresultVector[0].Value
							log.Debug().Msgf("in namespace %s pod %s container %s cpu usage is %f", namespace, pod.Name, container.Name, cpuUsage)
							containercpuinfomap[container.Name] = ContainerCpuResourceInfo{
								RequestCpu: container.Resources.Requests.Cpu(),
								LimitCpu:   container.Resources.Limits.Cpu(),
								CpuUsage:   cpuUsage,
							}

						}
					*/
					cpuUsage, err := Query(v1api, egctxcontainer, querycpu)
					if err != nil {
						return err
					}
					if cpuUsage != model.ZeroSample.Value {
						log.Debug().Msgf("in namespace %s pod %s container %s cpu usage is %f", namespace, pod.Name, container.Name, cpuUsage)
						containercpuinfomap[container.Name] = ContainerCpuResourceInfo{
							RequestCpu: container.Resources.Requests.Cpu(),
							LimitCpu:   container.Resources.Limits.Cpu(),
							CpuUsage:   cpuUsage,
						}
					}

					return nil
				})

			}
			err := egcontainer.Wait()
			if err != nil {
				return err
			}
			podcpuinfomap[pod.Name] = PodCpuInfo{
				ContainerCpuInfoLists: containercpuinfomap,
			}
			return nil
		})

	}

	if err := eg.Wait(); err != nil {
		return nil, err
	}
	containermaxcpuusage := make(map[string]float64)
	for _, podcpuinfo := range podcpuinfomap {
		for containername, containercpuinfo := range podcpuinfo.ContainerCpuInfoLists {
			containermaxcpuusage[containername] = math.Max(float64(containercpuinfo.CpuUsage), float64(containermaxcpuusage[containername]))
		}
	}
	for podname, podcpuinfo := range podcpuinfomap {
		podcpuinfo.ContainerMaxCpuUsageMap = containermaxcpuusage
		podcpuinfomap[podname] = podcpuinfo
	}

	return podcpuinfomap, nil
}

func GetRunningDays(pod corev1.Pod) int {
	var startTime time.Time
	var daysRunning int
	currentTime := time.Now().UTC()
	if pod.Status.StartTime != nil {
		startTime = pod.Status.StartTime.Time
		daysRunning = int(currentTime.Sub(startTime).Hours() / 24)
		if daysRunning < 1 {
			daysRunning = 1
		}
		if daysRunning > 15 {
			daysRunning = 15
		}
	} else {
		daysRunning = 15
	}
	return daysRunning
}

func Query(v1api v1.API, ctx context.Context, query string) (model.SampleValue, error) {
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

type PodMaxGetter interface {
	GetPodMax(pod corev1.Pod, namespace string, v1api v1.API, ctx context.Context, runningdays int) error
}
type PodCpuQuery struct {
	PodCpuInfo
}

func (podcpu *PodCpuQuery) GetPodMax(pod corev1.Pod, namespace string, v1api v1.API, ctx context.Context, runningdays int) error {
	//log.Debug().Msgf("in namespace %s pod %s running days is %d", namespace, pod.Name, runningdays)
	egcontainer, egctxcontainer := errgroup.WithContext(ctx)
	egcontainer.SetLimit(concurrentlimit)
	//podcpuinfomap := make(map[string]PodCpuInfo)
	containercpuinfomap := make(map[string]ContainerCpuResourceInfo)
	var containercpuinfosyncmap sync.Map
	//result := make(map[string]interface{})

	//containermu := &sync.Mutex{}
	for _, container := range pod.Spec.Containers {
		egcontainer.Go(func() error {
			querycpu := fmt.Sprintf("avg_over_time(rate(container_cpu_usage_seconds_total{container='%s',pod='%s', container!='POD',image!='',namespace='%s'}[5m])[%dd:5m])", container.Name, pod.Name, namespace, runningdays)
			cpuUsage, err := Query(v1api, egctxcontainer, querycpu)
			if err != nil {
				return err
			}
			if cpuUsage != model.ZeroSample.Value {
				log.Debug().Msgf("in namespace %s pod %s container %s cpu usage is %f", namespace, pod.Name, container.Name, cpuUsage)
				containercpuinfosyncmap.LoadOrStore(container.Name, ContainerCpuResourceInfo{
					RequestCpu: container.Resources.Requests.Cpu(),
					LimitCpu:   container.Resources.Limits.Cpu(),
					CpuUsage:   cpuUsage,
				})
			}

			return nil
		})

	}
	err := egcontainer.Wait()
	if err != nil {
		return err
	}
	containercpuinfosyncmap.Range(func(key, value interface{}) bool {
		containercpuinfomap[key.(string)] = value.(ContainerCpuResourceInfo)
		return true
	})
	podcpu.ContainerCpuInfoLists = containercpuinfomap
	return nil

	//	podcpuinfo := PodCpuInfo{
	//		ContainerCpuInfoLists: containercpuinfomap,
	//	}
	//podcpuinfomap[pod.Name] = podcpuinfo
	//	result[pod.Name] = podcpuinfo

	// return result,nil
}

type PodMemoryQuery struct {
	PodMemoryInfo
}

func (podmemory PodMemoryQuery) GetPodMax(pod corev1.Pod, namespace string, v1api v1.API, ctx context.Context, runningdays int) error {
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
			memoryUsage, err := Query(v1api, egctxcontainer, querymemory)
			if err != nil {
				return err
			}
			if memoryUsage != model.ZeroSample.Value {
				log.Debug().Msgf("in namespace %s pod %s container %s memory usage is %f", namespace, pod.Name, container.Name, memoryUsage)
				containermemoryinfosyncmap.LoadOrStore(container.Name, ContainerCpuResourceInfo{
					RequestCpu: container.Resources.Requests.Memory(),
					LimitCpu:   container.Resources.Limits.Memory(),
					CpuUsage:   memoryUsage,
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

/*
func GetPodMaxContainerCpuUsage (pod corev1.Pod, namespace string, v1api v1.API, ctx context.Context) (map[string]PodCpuInfo, error) {
	runningdays := GetRunningDays(pod)
	log.Debug().Msgf("in namespace %s pod %s running days is %d", namespace, pod.Name, runningdays)
	containers := pod.Spec.Containers
	egcontainer, egctxcontainer := errgroup.WithContext(ctx)
	egcontainer.SetLimit(concurrentlimit)
	podcpuinfomap := make(map[string]PodCpuInfo)
	containercpuinfomap := make(map[string]ContainerCpuResourceInfo)
	var containercpuinfosyncmap sync.Map
	//containermu := &sync.Mutex{}
	for _, container := range containers {
		egcontainer.Go(func() error {
			querycpu := fmt.Sprintf("avg_over_time(rate(container_cpu_usage_seconds_total{container='%s',pod='%s', container!='POD',image!='',namespace='%s'}[5m])[%dd:5m])", container.Name, pod.Name, namespace, runningdays)
				cpuUsage, err := Query(v1api, egctxcontainer, querycpu)
				if err != nil {
					return err
				}
				if cpuUsage != model.ZeroSample.Value {
					log.Debug().Msgf("in namespace %s pod %s container %s cpu usage is %f", namespace, pod.Name, container.Name, cpuUsage)
					containercpuinfosyncmap.LoadOrStore(container.Name, ContainerCpuResourceInfo{
						RequestCpu: container.Resources.Requests.Cpu(),
					LimitCpu:   container.Resources.Limits.Cpu(),
					CpuUsage:   cpuUsage,
				})
			}

			return nil
		})

	}
	err := egcontainer.Wait()
	if err != nil {
		return podcpuinfomap,err
	}
    containercpuinfosyncmap.Range(func(key, value interface{}) bool {
		containercpuinfomap[key.(string)] = value.(ContainerCpuResourceInfo)
		return true
	})


	podcpuinfomap[pod.Name] = PodCpuInfo{
		ContainerCpuInfoLists: containercpuinfomap,
	}
	return podcpuinfomap,nil
}
*/
