package config

import (
	"k8s.io/apimachinery/pkg/api/resource"
	"testing"

	"gotest.tools/assert"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	servingv1 "knative.dev/serving/pkg/apis/serving/v1"
)

func TestConfigInvalid(t *testing.T) {
	tt := []struct {
		name   string
		config []byte
	}{
		{
			name: "invalid_serviceType",
			config: []byte(`
metadata:
  name: test-service
service:
  image: gcr.io/knative-samples/knative-route-demo:blue
  serviceType: https
  port: 8080`),
		},
		{
			name: "missing_image",
			config: []byte(`
metadata:
  name: test-service
service:
  serviceType: http
  port: 8080`),
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := Parse(tc.config)
			assert.NilError(t, err)
			assert.Assert(t, cfg.Validate() != nil)
		})
	}
}

func TestConfigValid(t *testing.T) {
	validConfig := `
metadata:
  name: test-service
service:
  image: gcr.io/knative-samples/knative-route-demo:blue
  serviceType: http
  port: 8080
  serviceAccount:
    secretKey: secret
    mountPath: /secrets/
  cloudSqlProxy:
    instanceName: instance
  autoscaling:
    minScale: 1
    maxScale: 4
    window: 1h
  env:
    - name: AYAYA
      value: "ayaya"
    - name: YAYAYA
      valueFrom:
        secretKeyRef:
          name: secret
          key: ya
`

	expected := &Config{
		Metadata: Metadata{
			Name: "test-service",
		},
		Service: Service{
			Image:       "gcr.io/knative-samples/knative-route-demo:blue",
			ServiceType: "http",
			Port:        8080,
			ServiceAccount: &ServiceAccount{
				SecretKey: "secret",
				MountPath: "/secrets/",
			},
			CloudSQLProxy: &CloudSQLProxy{
				Enabled:      true,
				InstanceName: "instance",
			},
			AutoScaling: &AutoScaling{
				MinScale: 1,
				MaxScale: 4,
				Window:   "1h",
			},
			Env: []corev1.EnvVar{
				{
					Name:  "AYAYA",
					Value: "ayaya",
				},
				{
					Name: "YAYAYA",
					ValueFrom: &corev1.EnvVarSource{
						SecretKeyRef: &corev1.SecretKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{
								Name: "secret",
							},
							Key: "ya",
						},
					},
				},
			},
		},
	}

	got, err := Parse([]byte(validConfig))
	assert.NilError(t, err)
	assert.DeepEqual(t, expected, got)
}

func TestBuildKnService(t *testing.T) {
	config := &Config{
		Metadata: Metadata{
			Name: "test-service",
		},
		Service: Service{
			Image:       "image",
			ServiceType: "grpc",
			Port:        8080,
			ServiceAccount: &ServiceAccount{
				SecretKey: "secret",
				MountPath: "/secrets/",
			},
			CloudSQLProxy: &CloudSQLProxy{
				Enabled:      true,
				InstanceName: "instance",
			},
			AutoScaling: &AutoScaling{
				MinScale: 1,
				MaxScale: 4,
				Window:   "1h",
			},
			Resources: &Resources{
				Requests: &ResourceList{
					Cpu:    resource.MustParse("1"),
					Memory: resource.MustParse("1G"),
				},
				Limits: &ResourceList{
					Cpu:    resource.MustParse("0.5"),
					Memory: resource.MustParse("1G"),
				},
			},
			Env: []corev1.EnvVar{
				{
					Name:  "AYAYA",
					Value: "ayaya",
				},
			},
		},
	}

	expected := &servingv1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name: "test-service",
		},
		Spec: servingv1.ServiceSpec{
			ConfigurationSpec: servingv1.ConfigurationSpec{
				Template: servingv1.RevisionTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{
						Annotations: map[string]string{
							"autoscaling.knative.dev/minScale":     "1",
							"autoscaling.knative.dev/maxScale":     "4",
							"autoscaling.knative.dev/window":       "1h",
							"autoscaling.knative.dev/initialScale": "1",
							"sidecar.istio.io/logLevel":            "warning",
						},
						Labels: map[string]string{
							LabelRevisionName: "test-service-00001",
						},
						Name: "test-service-00001",
					},
					Spec: servingv1.RevisionSpec{
						PodSpec: corev1.PodSpec{
							Affinity: &corev1.Affinity{
								PodAntiAffinity: &corev1.PodAntiAffinity{
									PreferredDuringSchedulingIgnoredDuringExecution: []corev1.WeightedPodAffinityTerm{
										{
											Weight: 100,
											PodAffinityTerm: corev1.PodAffinityTerm{
												LabelSelector: &metav1.LabelSelector{
													MatchLabels: map[string]string{
														LabelRevisionName: "test-service-00001",
													},
												},
												TopologyKey: "kubernetes.io/hostname",
											},
										},
									},
								},
							},
							Volumes: []corev1.Volume{
								{
									Name: "google-application-credentials",
									VolumeSource: corev1.VolumeSource{
										Secret: &corev1.SecretVolumeSource{
											SecretName: "secret",
										},
									},
								},
							},
							Containers: []corev1.Container{
								{
									Name:  "test-service",
									Image: "image",
									Ports: []corev1.ContainerPort{
										{
											Name:          "h2c",
											ContainerPort: int32(8080),
										},
									},
									Env: []corev1.EnvVar{
										{
											Name:  "AYAYA",
											Value: "ayaya",
										},
									},
									Resources: corev1.ResourceRequirements{
										Requests: map[corev1.ResourceName]resource.Quantity{
											corev1.ResourceCPU:    resource.MustParse("1"),
											corev1.ResourceMemory: resource.MustParse("1G"),
										},
										Limits: map[corev1.ResourceName]resource.Quantity{
											corev1.ResourceCPU:    resource.MustParse("0.5"),
											corev1.ResourceMemory: resource.MustParse("1G"),
										},
									},
									ReadinessProbe: &corev1.Probe{
										ProbeHandler: corev1.ProbeHandler{
											Exec: &corev1.ExecAction{
												Command: []string{"/bin/grpc-health-probe", "-addr=:8080"},
											},
										},
										InitialDelaySeconds: 5,
									},
									ImagePullPolicy: "IfNotPresent",
									VolumeMounts: []corev1.VolumeMount{
										{
											Name:      "google-application-credentials",
											ReadOnly:  true,
											MountPath: "/secrets/",
										},
									},
								},
								{
									Name:  "cloud-sql-proxy",
									Image: "gcr.io/cloudsql-docker/gce-proxy:1.33",
									Command: []string{
										"/cloud_sql_proxy",
										"-credential_file=/secrets/service_account.json",
										"-instances=instance=tcp:3306",
										"--quiet",
										"--structured_logs",
									},
									VolumeMounts: []corev1.VolumeMount{
										{
											Name:      "google-application-credentials",
											ReadOnly:  true,
											MountPath: "/secrets/",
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
	got := config.BuildKnService("test-service-00001")

	// compare containers
	for i, container := range got.Spec.Template.Spec.Containers {
		assert.DeepEqual(t, expected.Spec.Template.Spec.Containers[i], container)
	}
	// compare the rest
	got.Spec.Template.Spec.Containers = nil
	expected.Spec.Template.Spec.Containers = nil
	assert.DeepEqual(t, expected, got)
}
