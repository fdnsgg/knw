package commands

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/getground/knw/internal/pkg/knw/istio"
	"k8s.io/client-go/kubernetes"

	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"

	_ "k8s.io/client-go/plugin/pkg/client/auth/gcp"

	knerrors "knative.dev/client/pkg/errors"
	clientservingv1 "knative.dev/client/pkg/serving/v1"
	servingv1client "knative.dev/serving/pkg/client/clientset/versioned/typed/serving/v1"
)

type Params struct {
	Output io.Writer

	KubeCfgPath  string
	KubeContext  string
	KubeCluster  string
	ClientConfig clientcmd.ClientConfig

	NewServingClientFunc func(namespace string) (clientservingv1.KnServingClient, error)
	NewK8sClientFunc     func() (kubernetes.Interface, error)
	NewIstioClientFunc   func() (istio.Client, error)
}

func (params *Params) NewServingClient(namespace string) (clientservingv1.KnServingClient, error) {
	if params.NewServingClientFunc != nil {
		return params.NewServingClientFunc(namespace)
	}
	restConfig, err := params.RestConfig()
	if err != nil {
		return nil, err
	}

	client, err := servingv1client.NewForConfig(restConfig)
	if err != nil {
		return nil, err
	}
	return clientservingv1.NewKnServingClient(client, namespace), nil
}

func (params *Params) NewK8sClient() (kubernetes.Interface, error) {
	if params.NewK8sClientFunc != nil {
		return params.NewK8sClientFunc()
	}

	restConfig, err := params.RestConfig()
	if err != nil {
		return nil, err
	}
	return kubernetes.NewForConfig(restConfig)
}

func (params *Params) NewIstioClient() (istio.Client, error) {
	if params.NewIstioClientFunc != nil {
		return params.NewIstioClientFunc()
	}

	restConfig, err := params.RestConfig()
	if err != nil {
		return nil, err
	}
	return istio.NewForConfig(restConfig)
}

// RestConfig returns REST config, which can be to use to create specific clientset
func (params *Params) RestConfig() (*rest.Config, error) {
	var err error

	if params.ClientConfig == nil {
		params.ClientConfig, err = params.GetClientConfig()
		if err != nil {
			return nil, knerrors.GetError(err)
		}
	}

	config, err := params.ClientConfig.ClientConfig()
	if err != nil {
		return nil, knerrors.GetError(err)
	}

	return config, nil
}

// GetClientConfig gets ClientConfig from KubeCfgPath
func (params *Params) GetClientConfig() (clientcmd.ClientConfig, error) {
	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	configOverrides := &clientcmd.ConfigOverrides{}
	if params.KubeContext != "" {
		configOverrides.CurrentContext = params.KubeContext
	}
	if params.KubeCluster != "" {
		configOverrides.Context.Cluster = params.KubeCluster
	}
	if len(params.KubeCfgPath) == 0 {
		return clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, configOverrides), nil
	}

	_, err := os.Stat(params.KubeCfgPath)
	if err == nil {
		loadingRules.ExplicitPath = params.KubeCfgPath
		return clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, configOverrides), nil
	}

	if !os.IsNotExist(err) {
		return nil, err
	}

	paths := filepath.SplitList(params.KubeCfgPath)
	if len(paths) > 1 {
		return nil, fmt.Errorf("can not find config file. '%s' looks like a path. "+
			"Please use the env var KUBECONFIG if you want to check for multiple configuration files", params.KubeCfgPath)
	}
	return nil, fmt.Errorf("config file '%s' can not be found", params.KubeCfgPath)
}
