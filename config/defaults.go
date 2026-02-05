package config

var (
	// Default autoscaling values.
	defaultAutoScalingConfig = &AutoScaling{
		MinScale: 1,
		MaxScale: 3,
		Window:   "1h",
	}

	// defaultReadinessProbeValues
	defaultReadinessProbe = &ReadinessProbe{
		Path:                "/ping",
		InitialDelaySeconds: 5,
	}

	defaultGateway = "istio-system/wildcard-ext"
)

func fillDefaults(cfg *Config) {
	if cfg.Service.AutoScaling == nil {
		cfg.Service.AutoScaling = defaultAutoScalingConfig
	} else if cfg.Service.AutoScaling.Window == "" {
		cfg.Service.AutoScaling.Window = defaultAutoScalingConfig.Window
	}

	if cfg.Service.ReadinessProbe == nil {
		cfg.Service.ReadinessProbe = defaultReadinessProbe
	} else {
		if cfg.Service.ReadinessProbe.InitialDelaySeconds == 0 {
			cfg.Service.ReadinessProbe.InitialDelaySeconds = defaultReadinessProbe.InitialDelaySeconds
		}
		if cfg.Service.ServiceType == ServiceTypeHttp && cfg.Service.ReadinessProbe.Path == "" {
			cfg.Service.ReadinessProbe.Path = defaultReadinessProbe.Path
		}
	}

	if cfg.Service.ExtService != nil && cfg.Service.ExtService.Gateway == "" {
		cfg.Service.ExtService.Gateway = defaultGateway
	}
}
