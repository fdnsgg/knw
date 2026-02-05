package service

import (
	"bytes"

	"github.com/getground/knw/internal/pkg/knw/istio"
	"k8s.io/client-go/kubernetes"

	"github.com/getground/knw/internal/pkg/knw/commands"
	clientservingv1 "knative.dev/client/pkg/serving/v1"
)

func executeServiceCommand(knClient clientservingv1.KnServingClient, k8sClient kubernetes.Interface, istioClient istio.Client,
	args ...string) (string, error) {
	params := &commands.Params{}
	output := new(bytes.Buffer)
	params.Output = output

	params.NewServingClientFunc = func(namespace string) (clientservingv1.KnServingClient, error) {
		return knClient, nil
	}

	params.NewK8sClientFunc = func() (kubernetes.Interface, error) {
		return k8sClient, nil
	}

	params.NewIstioClientFunc = func() (istio.Client, error) {
		return istioClient, nil
	}

	cmd := NewServiceCommand(params)
	cmd.SetArgs(args)
	cmd.SetOut(output)

	err := cmd.Execute()
	return output.String(), err
}
