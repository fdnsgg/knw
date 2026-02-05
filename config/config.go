package config

import (
	"github.com/ghodss/yaml"
	"github.com/go-playground/validator/v10"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	servingv1 "knative.dev/serving/pkg/apis/serving/v1"
)

const (
	ServiceTypeGrpc = "grpc"
	ServiceTypeHttp = "http"
)

const (
	LabelRevisionName = "getground.co.uk/revisionName"
)

type Config struct {
	// Metadata defines the service metadata.
	Metadata Metadata `yaml:"metadata" validate:"required"`

	// Service defines the service.
	Service Service `yaml:"service" validate:"required"`
}

type Metadata struct {
	// Name of the service.
	Name string `yaml:"name" validate:"required"`

	// Namespace to deploy the service in.
	Namespace string `yaml:"namespace"`
}

type Service struct {
	// ExtService contains configuration for if the service is to be
	// exposed to the internet.
	ExtService *VirtualService `yaml:"extService"`

	// Image of the application.
	Image string `yaml:"image" validate:"required"`

	// ServiceType is the service type. Either "grpc" or "http".
	ServiceType string `yaml:"serviceType" validate:"oneof=grpc http"`

	// Port is the container port to expose.
	Port int `yaml:"port" validate:"required"`

	// ServiceAccount is the service account to mount onto the pod.
	ServiceAccount *ServiceAccount `yaml:"serviceAccount"`

	// CloudSQLProxy indicates if cloud sql proxy is to be mounted onto the service.
	// This is required if the service requires access to cloud sql.
	CloudSQLProxy *CloudSQLProxy `yaml:"cloudSqlProxy"`

	// AutoScaling configures autoscaling for this service.
	AutoScaling *AutoScaling `yaml:"autoScaling"`

	// ReadinessProbe configures the readiness probe for this service.
	ReadinessProbe *ReadinessProbe `yaml:"readinessProbe"`

	// Resources configures the resources allocated to the deployment.
	Resources *Resources `yaml:"resources"`

	// Env is the list of environment variables to inject into the application.
	Env []corev1.EnvVar `yaml:"env"`
}

type Env struct {
	// Name of the environment variable.
	Name string `yaml:"name" validate:"required"`

	// Value of the environment variable.
	Value string `yaml:"value" validate:"required"`
}

// Parse parses the config into the configuration struct.
func Parse(config []byte) (*Config, error) {
	cfg := Config{}
	err := yaml.Unmarshal(config, &cfg)
	if err != nil {
		return nil, err
	}
	if cfg.Service.CloudSQLProxy != nil {
		cfg.Service.CloudSQLProxy.Enabled = true
	}
	return &cfg, nil
}

// Validate validates the config.
func (cfg *Config) Validate() error {
	validate := validator.New()
	return validate.Struct(cfg)
}

// BuildKnService builds the knative service spec from the service configuration.
// The service route definition will be modified at the command depending on the
// parameters set.
func (cfg *Config) BuildKnService(revisionName string) *servingv1.Service {

	fillDefaults(cfg)

	containers := []corev1.Container{cfg.buildUserContainer()}
	if cfg.Service.CloudSQLProxy != nil && cfg.Service.CloudSQLProxy.Enabled {
		containers = append(containers, cfg.Service.CloudSQLProxy.buildContainer(cfg.Service.ServiceAccount))
	}

	var volumes []corev1.Volume
	if cfg.Service.ServiceAccount != nil {
		serviceAccountVolume, _ := cfg.Service.ServiceAccount.buildVolume()
		volumes = append(volumes, serviceAccountVolume)
	}

	annotations := cfg.Service.AutoScaling.buildAnnotations()
	annotations["sidecar.istio.io/logLevel"] = "warning"

	svc := &servingv1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name: cfg.Metadata.Name,
		},
		Spec: servingv1.ServiceSpec{
			ConfigurationSpec: servingv1.ConfigurationSpec{
				Template: servingv1.RevisionTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{
						Name:        revisionName,
						Annotations: annotations,
						Labels: map[string]string{
							LabelRevisionName: revisionName,
						},
					},
					Spec: servingv1.RevisionSpec{
						PodSpec: corev1.PodSpec{
							Volumes:    volumes,
							Containers: containers,
							Affinity: &corev1.Affinity{
								PodAntiAffinity: &corev1.PodAntiAffinity{
									PreferredDuringSchedulingIgnoredDuringExecution: []corev1.WeightedPodAffinityTerm{
										{
											Weight: 100,
											PodAffinityTerm: corev1.PodAffinityTerm{
												LabelSelector: &metav1.LabelSelector{
													MatchLabels: map[string]string{
														LabelRevisionName: revisionName,
													},
												},
												TopologyKey: "kubernetes.io/hostname",
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	return svc
}

func (cfg *Config) buildUserContainer() corev1.Container {
	var containerPort corev1.ContainerPort

	switch cfg.Service.ServiceType {
	case ServiceTypeGrpc:
		containerPort = corev1.ContainerPort{
			Name:          "h2c",
			ContainerPort: int32(cfg.Service.Port),
		}
	case ServiceTypeHttp:
		containerPort = corev1.ContainerPort{
			Name:          "http1",
			ContainerPort: int32(cfg.Service.Port),
		}
	}

	var volumeMounts []corev1.VolumeMount
	if cfg.Service.ServiceAccount != nil {
		_, vmount := cfg.Service.ServiceAccount.buildVolume()
		volumeMounts = append(volumeMounts, vmount)
	}

	resources := corev1.ResourceRequirements{}
	if cfg.Service.Resources != nil {
		if cfg.Service.Resources.Requests != nil {
			resources.Requests = map[corev1.ResourceName]resource.Quantity{
				corev1.ResourceCPU:    cfg.Service.Resources.Requests.Cpu,
				corev1.ResourceMemory: cfg.Service.Resources.Requests.Memory,
			}
		}
		if cfg.Service.Resources.Limits != nil {
			resources.Limits = map[corev1.ResourceName]resource.Quantity{
				corev1.ResourceCPU:    cfg.Service.Resources.Limits.Cpu,
				corev1.ResourceMemory: cfg.Service.Resources.Limits.Memory,
			}
		}
	}

	return corev1.Container{
		Name:            cfg.Metadata.Name,
		Image:           cfg.Service.Image,
		Ports:           []corev1.ContainerPort{containerPort},
		Env:             cfg.Service.Env,
		Resources:       resources,
		VolumeMounts:    volumeMounts,
		ReadinessProbe:  cfg.Service.ReadinessProbe.BuildReadinessProbe(cfg.Service.ServiceType, cfg.Service.Port),
		ImagePullPolicy: "IfNotPresent",
	}
}
