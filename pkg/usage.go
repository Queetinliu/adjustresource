package pkg

import (
	"context"
	"fmt"
	"time"

	"github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
	"github.com/rs/zerolog/log"
	corev1 "k8s.io/api/core/v1"
)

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
