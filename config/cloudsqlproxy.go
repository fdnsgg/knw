package config

import (
	"fmt"

	corev1 "k8s.io/api/core/v1"
)

type CloudSQLProxy struct {
	// Enabled indicates if cloud secret proxy should be mounted in the pod.
	Enabled bool `yaml:"enabled"`

	// InstanceName is the name of the cloud sql instance to connect to. Will be ignored if enabled is false.
	InstanceName string `yaml:"instanceName" validate:"required_if=Enabled true"`
}

func (csp *CloudSQLProxy) buildContainer(serviceAccount *ServiceAccount) corev1.Container {
	_, vmount := serviceAccount.buildVolume()
	return corev1.Container{
		Name:  "cloud-sql-proxy",
		Image: "gcr.io/cloudsql-docker/gce-proxy:1.33",
		Command: []string{
			"/cloud_sql_proxy",
			"-credential_file=/secrets/service_account.json",
			fmt.Sprintf("-instances=%s=tcp:3306", csp.InstanceName),
			"--quiet",
			"--structured_logs",
		},
		VolumeMounts: []corev1.VolumeMount{
			vmount,
		},
	}
}
