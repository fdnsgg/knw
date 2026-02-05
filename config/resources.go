package config

import "k8s.io/apimachinery/pkg/api/resource"

type Resources struct {
	// Requests indicates the requested resources for this container.
	Requests *ResourceList `yaml:"requests"`
	// Limits indicates the resource limits for this container.
	Limits *ResourceList `yaml:"limits"`
}

type ResourceList struct {
	Cpu resource.Quantity `yaml:"cpu"`
	Memory resource.Quantity `yaml:"memory"`
}
