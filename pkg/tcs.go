package pkg

import (
	"fmt"
	"strconv"
	"time"

	"adjustcpurequest/pkg/tcecloud-sdk-go/tcecloud/common"
	"adjustcpurequest/pkg/tcecloud-sdk-go/tcecloud/common/errors"
	"adjustcpurequest/pkg/tcecloud-sdk-go/tcecloud/common/profile"
	infrastore "adjustcpurequest/pkg/tcecloud-sdk-go/tcecloud/infrastore/v20200630"

	"github.com/avast/retry-go"
	"github.com/prometheus/common/model"
	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"
)

var retryStrategy = []retry.Option{
	retry.Delay(100 * time.Millisecond),
	retry.DelayType(retry.FixedDelay),
	retry.Attempts(6),
	retry.LastErrorOnly(true),
}

var secretkey, secretid string

func init() {
	viper.SetConfigName("tcssecret")
	viper.SetConfigType("toml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("/etc/tcecloudcredential/")
	err := viper.ReadInConfig()
	if err != nil {
		panic(fmt.Sprintf("Fatal error config file: %s \n", err))
	}
	secretid = viper.Get("secretid").(string)
	secretkey = viper.Get("secretkey").(string)

}

func Querytcs(clusterctx, query string, starttime string) (model.SampleValue, error) {
	client, err := NewTcsClient(clusterctx)
	if err != nil {
		return model.ZeroSample.Value, err
	}
	request := GenerateRequest(query, starttime)
	var response *infrastore.CompleteResponse
	var requesterr error
	err = retry.Do(
		func() error {
			response, requesterr = client.ProxyAllDataSourceRequestByName(request)
			retry.RetryIf(func(err error) bool {
				if _, ok := err.(*errors.TceCloudSDKError); ok {
					log.Debug().Msgf("the request params is: start %s,query %s", *request.Params.Start, *request.Params.Query)
					return true
				}
				return false
			})
			if requesterr != nil {
				return requesterr
			}
			return nil
		},
		retryStrategy...,
	)
	//response, err := client.ProxyAllDataSourceRequestByName(request)
	//if _, ok := err.(*errors.TceCloudSDKError); ok {
	//	log.Debug().Msgf("the request params is: start %s,query %s", *request.Params.Start, *request.Params.Query)
	//	return model.ZeroSample.Value, fmt.Errorf("An API error has returned: %s", err)
	//}
	if err != nil {
		log.Debug().Msgf("the request params is: start %s,query %s", *request.Params.Start, *request.Params.Query)
		return model.ZeroSample.Value, fmt.Errorf("an unknown error has returned: %s", err)
	}
	if response == nil {
		return model.ZeroSample.Value, fmt.Errorf("no response returned")
	}
	results := response.Response.Data.Result
	if len(results) == 0 {
		log.Warn().Msgf("No result returned for query %s", query)
		return model.ZeroSample.Value, nil
	}
	if len(results) > 1 {
		log.Warn().Msgf("More than one result returned for query %s", query)
		return model.ZeroSample.Value, nil
	}
	result := results[0].Values[0][1]
	// if result is tring, convert to float64
	resultstring, ok := result.(string)
	if !ok {
		log.Warn().Msgf("Result is not string for query %s", query)
		return model.ZeroSample.Value, nil
	}
	resultfloat, err := strconv.ParseFloat(resultstring, 64)
	if err != nil {
		log.Warn().Msgf("convert string %s to float with err:%s", query, err)
		return model.ZeroSample.Value, nil
	}
	return model.SampleValue(resultfloat), nil

}

func NewTcsClient(clusterctx string) (*infrastore.Client, error) {
	credential := common.NewCredential(secretid, secretkey)
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.Endpoint = clusterctxprometheusmap[clusterctx]
	client, err := infrastore.NewClient(credential, "wuhan", cpf)
	if err != nil {
		return nil, err
	}
	return client, nil
}

func GenerateRequest(query, starttime string) *infrastore.ProxyAllDataSourceRequestByNameRequest {
	request := infrastore.NewProxyAllDataSourceRequestByNameRequest()
	request.AdditionalPath = common.StringPtr("query_range")
	request.Method = common.StringPtr("GET")
	request.Name = common.StringPtr("Metrics")
	request.Params = &infrastore.DataQueryParams{
		Step:  common.StringPtr("300s"),
		Start: common.StringPtr(starttime),
		End:   common.StringPtr(starttime),
		Query: common.StringPtr(query)}
	return request
}
