package pkg

import (
	"fmt"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

func GetClientSet(k8sctxname, kubeconfig string) (*kubernetes.Clientset, error) {
	config, err := buildConfigFromFlags(k8sctxname, kubeconfig)
	if err != nil {
		return nil, fmt.Errorf("build config from flags with error:%w", err)
		//panic(err.Error())
	}

	// creates the clientset
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("create clientset from config with error:%w", err)

		//panic(err.Error())
	}
	return clientset, nil
}

// copy from https://github.com/kubernetes/client-go/issues/192#issuecomment-349564767
func buildConfigFromFlags(context, kubeconfigPath string) (*rest.Config, error) {
	return clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		&clientcmd.ClientConfigLoadingRules{ExplicitPath: kubeconfigPath},
		&clientcmd.ConfigOverrides{
			CurrentContext: context,
		}).ClientConfig()
}
