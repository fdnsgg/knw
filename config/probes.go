package config

import (
	"fmt"

	corev1 "k8s.io/api/core/v1"
)

type ReadinessProbe struct {
	// Path to call to determine if the application is ready. Only applicable for
	// http services. Defaults to "/ping"
	Path string `yaml:"path"`

	// InitialDelaySeconds initial delay in seconds before the ReadinessProbe is called.
	InitialDelaySeconds int `yaml:"initialDelaySeconds"`
}

// BuildReadinessProbe builds the readiness probe.
func (p *ReadinessProbe) BuildReadinessProbe(serviceType string, port int) *corev1.Probe {
	switch serviceType {
	case ServiceTypeGrpc:
		return &corev1.Probe{
			ProbeHandler: corev1.ProbeHandler{
				Exec: &corev1.ExecAction{
					Command: []string{"/bin/grpc-health-probe", fmt.Sprintf("-addr=:%d", port)},
				},
			},
			InitialDelaySeconds: int32(p.InitialDelaySeconds),
		}
	case ServiceTypeHttp:
		return &corev1.Probe{
			ProbeHandler: corev1.ProbeHandler{
				HTTPGet: &corev1.HTTPGetAction{
					Path: p.Path,
				},
			},
			InitialDelaySeconds: int32(p.InitialDelaySeconds),
		}
	}
	return nil
}
