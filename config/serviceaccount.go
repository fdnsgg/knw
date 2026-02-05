package config

import corev1 "k8s.io/api/core/v1"

type ServiceAccount struct {
	// SecretKey is the kubernetes secret name of the service account to mount onto the pod.
	SecretKey string `yaml:"secretKey" validate:"required"`

	// MountPath is the mount path to mount the service account key to. Defaults to /secrets.
	MountPath string `yaml:"mountPath"`
}

func (sa *ServiceAccount) buildVolume() (corev1.Volume, corev1.VolumeMount) {
	volume := corev1.Volume{
		Name: "google-application-credentials",
		VolumeSource: corev1.VolumeSource{
			Secret: &corev1.SecretVolumeSource{
				SecretName: sa.SecretKey,
			},
		},
	}
	if sa.MountPath == "" {
		sa.MountPath = "/secrets/"
	}
	volumeMount := corev1.VolumeMount{
		Name:      "google-application-credentials",
		ReadOnly:  true,
		MountPath: sa.MountPath,
	}
	return volume, volumeMount
}
