package config

import (
	"fmt"

	networkingv1beta1 "istio.io/api/networking/v1beta1"
	v1beta1 "istio.io/client-go/pkg/apis/networking/v1beta1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type VirtualService struct {
	Gateway string `yaml:"gateway"`
	Host    string `yaml:"host"`
}

type Destination struct {
	Name      string
	Namespace string
	Revision  string
	Port      int32
}

func (vs *VirtualService) BuildVirtualService(dest *Destination) *v1beta1.VirtualService {
	host := fmt.Sprintf("%s.%s.svc.cluster.local", dest.Revision, dest.Namespace)
	return &v1beta1.VirtualService{
		ObjectMeta: v1.ObjectMeta{
			Name:      dest.Name,
			Namespace: dest.Namespace,
		},
		Spec: networkingv1beta1.VirtualService{
			Hosts: []string{
				vs.Host,
			},
			Gateways: []string{
				vs.Gateway,
			},
			Http: []*networkingv1beta1.HTTPRoute{
				{
					Name: "default",
					Match: []*networkingv1beta1.HTTPMatchRequest{
						{
							Authority: &networkingv1beta1.StringMatch{
								MatchType: &networkingv1beta1.StringMatch_Prefix{
									Prefix: vs.Host,
								},
							},
							Gateways: []string{
								vs.Gateway,
							},
						},
					},
					Route: []*networkingv1beta1.HTTPRouteDestination{
						{
							Destination: &networkingv1beta1.Destination{
								Host: host,
								Port: &networkingv1beta1.PortSelector{
									Number: uint32(dest.Port),
								},
							},
							Headers: &networkingv1beta1.Headers{
								Request: &networkingv1beta1.Headers_HeaderOperations{
									Set: map[string]string{
										"Knative-Serving-Namespace": dest.Namespace,
										"Knative-Serving-Revision":  dest.Revision,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}
