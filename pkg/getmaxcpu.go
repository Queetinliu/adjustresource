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

func GetPodsMaxContainerCpuUsage(v1api v1.API, clientset *kubernetes.Clientset, ctx context.Context, pods *corev1.PodList, namespace string) (map[string]PodCpuInfo, error) {
	eg, egctx := errgroup.WithContext(ctx)
	eg.SetLimit(concurrentlimit)
	podcpuinfomap := make(map[string]PodCpuInfo)
	var podcpuinfosyncmap sync.Map
	for _, pod := range pods.Items {
		// get containers in the pod
		eg.Go(func() error {
			runningdays := GetRunningDays(pod)
			log.Debug().Msgf("in namespace %s pod %s running days is %d", namespace, pod.Name, runningdays)
			podcpuquery := &PodCpuQuery{}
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

/*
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
*/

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
