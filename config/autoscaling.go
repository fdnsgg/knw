package config

import "strconv"

type AutoScaling struct {
	// MinScale is the minimum number of replicas a service can scale down to. Note that scaling from zero will
	// cause latency to increase during the scaling up period.
	MinScale int `yaml:"minScale" validate:"gte=0"`

	// MaxScale is the maximum number of replicas a service can scale up to.
	MaxScale int `yaml:"maxScale" validate:"gte=1"`

	// Window is the window defining the amount of historical data that the Autoscaler takes into account,
	// and are used to smooth the data over the specified amount of time. The shorter these windows are,
	// the more quickly the Autoscaler will react.
	// Allowed values: Duration, 6s <= value <= 1h
	Window string `yaml:"window"`
}

func (as *AutoScaling) buildAnnotations() map[string]string {
	return map[string]string{
		"autoscaling.knative.dev/minScale":     strconv.Itoa(as.MinScale),
		"autoscaling.knative.dev/maxScale":     strconv.Itoa(as.MaxScale),
		"autoscaling.knative.dev/window":       as.Window,
		"autoscaling.knative.dev/initialScale": strconv.Itoa(as.MinScale),
	}
}
