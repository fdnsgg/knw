package istio

import (
	"context"
	"errors"

	v1beta1 "istio.io/client-go/pkg/apis/networking/v1beta1"
	networkingv1beta1 "istio.io/client-go/pkg/clientset/versioned/typed/networking/v1beta1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"
)

type Client interface {
	// GetVirtualService gets the virtual service with that name.
	GetVirtualService(ctx context.Context, namespace string, name string) (*v1beta1.VirtualService, error)
	// ApplyVirtualService creates the virtualservice if not exists, else updates it.
	ApplyVirtualService(ctx context.Context, namespace string, vs *v1beta1.VirtualService) error
	// VirtualServiceExists checks if a virtualservice of the given name exists.
	VirtualServiceExists(ctx context.Context, namespace string, name string) bool
	// DeleteVirtualService deletes the virtual service.
	DeleteVirtualService(ctx context.Context, namespace string, name string) error
}

type client struct {
	istio *networkingv1beta1.NetworkingV1beta1Client
}

// NewForConfig creates a new istio client from k8s config.
func NewForConfig(config *rest.Config) (Client, error) {
	istioClientSet, err := networkingv1beta1.NewForConfig(config)
	if err != nil {
		return nil, err
	}
	return &client{
		istio: istioClientSet,
	}, nil
}

func (c *client) GetVirtualService(ctx context.Context, namespace string, name string) (*v1beta1.VirtualService, error) {
	return c.istio.VirtualServices(namespace).Get(ctx, name, v1.GetOptions{})
}

func (c *client) ApplyVirtualService(ctx context.Context, namespace string,
	vs *v1beta1.VirtualService) error {

	if oldvs, err := c.GetVirtualService(ctx, namespace, vs.Name); err != nil {
		_, err := c.istio.VirtualServices(namespace).Create(ctx, vs, v1.CreateOptions{})
		return err
	} else {
		vs.ObjectMeta.ResourceVersion = oldvs.ObjectMeta.ResourceVersion
		_, err := c.istio.VirtualServices(namespace).Update(ctx, vs, v1.UpdateOptions{})
		return err
	}
}

func (c *client) VirtualServiceExists(ctx context.Context, namespace string, name string) bool {
	_, err := c.istio.VirtualServices(namespace).Get(ctx, name, v1.GetOptions{})
	if err == nil {
		return true
	}
	return false
}

func (c *client) DeleteVirtualService(ctx context.Context, namespace string, name string) error {
	if c.VirtualServiceExists(ctx, namespace, name) {
		return c.istio.VirtualServices(namespace).Delete(ctx, name, v1.DeleteOptions{})
	}
	return errors.New("tried to delete service that does not exist")
}
