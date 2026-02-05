package version

import (
	"context"
	"errors"
	"fmt"
	"time"

	clientservingv1 "knative.dev/client/pkg/serving/v1"

	"github.com/getground/knw/config"

	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/getground/knw/internal/pkg/knw/commands"
	"github.com/getground/knw/internal/pkg/knw/flags"
	"github.com/spf13/cobra"
	servingv1 "knative.dev/serving/pkg/apis/serving/v1"
)

// NewVersionMigrateCommand returns a version migrate command
func NewVersionMigrateCommand(p *commands.Params) *cobra.Command {
	var waitFlags flags.WaitFlags
	var serviceName string

	versionMigrateCommand := &cobra.Command{
		Use:   "migrate VERSION -s SERVICE_NAME [-n NAMESPACE] [--wait] [--wait-timeout WAIT_TIMEOUT]",
		Short: "migrate traffic to version",
		Example: `
	# Migrate traffic to a specific version
	knw version migrate version -s svc1`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			if len(args) == 0 {
				return errors.New("insufficient arguments. service name must be provided")
			}
			version := args[0]

			ns, err := flags.GetNamespace(cmd)
			if err != nil {
				return err
			}
			kn, err := p.NewServingClient(ns)
			if err != nil {
				return err
			}

			// check if the revision exists
			revisionName := fmt.Sprintf("%s-%s", serviceName, version)
			revision, err := kn.GetRevision(ctx, revisionName)
			if err != nil {
				return fmt.Errorf("could not find version %s for service %s. is the namespace correct?", version, serviceName)
			}

			// migrate traffic
			svc, err := kn.GetService(ctx, serviceName)
			if err != nil {
				return err
			}
			pct := int64(100)
			svc.Spec.RouteSpec.Traffic = []servingv1.TrafficTarget{
				{
					RevisionName: revision.Name,
					Percent:      &pct,
				},
			}
			_, err = kn.UpdateService(ctx, svc)
			if err != nil {
				return err
			}

			if waitFlags.Wait {

				err, timeWaited := kn.WaitForService(ctx, serviceName,
					clientservingv1.WaitConfig{Timeout: time.Second * time.Duration(waitFlags.TimeoutInSeconds)},
					func(durationSinceState time.Duration, message string) {})
				if err != nil {
					return fmt.Errorf("timed out after %s waiting for service to be ready", timeWaited.String())
				}
			}

			err = updateVirtualService(ctx, p, ns, serviceName, revision.Name)
			if err != nil {
				return fmt.Errorf("failed to update virtualservice: %w", err)
			}

			_, err = p.Output.Write([]byte(fmt.Sprintf(
				"successfully migrated traffic to version %s for service %s\n", version, serviceName)))
			return err
		},
	}

	versionMigrateCommand.Flags().StringVarP(&serviceName, "service", "s", "", "Service to migrate the version for.")
	flags.AddNamespaceFlags(versionMigrateCommand)
	waitFlags.AddWaitFlags(versionMigrateCommand)

	return versionMigrateCommand
}

func updateVirtualService(ctx context.Context, p *commands.Params, ns string, serviceName string, revisionName string) error {
	istioClient, err := p.NewIstioClient()
	if err != nil {
		return fmt.Errorf("failed to get istio client: %w", err)
	}

	if !istioClient.VirtualServiceExists(ctx, ns, serviceName) {
		return nil
	}

	// update to point to new revision
	vs, err := istioClient.GetVirtualService(ctx, ns, serviceName)
	if err != nil {
		return fmt.Errorf("failed to get virtualservice: %w", err)
	}

	kcli, err := p.NewK8sClient()
	if err != nil {
		return fmt.Errorf("error getting kubernetes client: %w", err)
	}

	kubeSvc, err := kcli.CoreV1().Services(ns).Get(ctx, revisionName, v1.GetOptions{})
	if err != nil {
		return fmt.Errorf("error getting kubernetes service: %w", err)
	}

	var portNo int32
	for _, port := range kubeSvc.Spec.Ports {
		if port.Name == "http2" || port.Name == "http" {
			portNo = port.Port
		}
	}

	cfgVs := &config.VirtualService{
		Gateway: vs.Spec.Gateways[0],
		Host:    vs.Spec.Hosts[0],
	}
	newVs := cfgVs.BuildVirtualService(&config.Destination{
		Name:      vs.Name,
		Namespace: vs.Namespace,
		Revision:  revisionName,
		Port:      portNo,
	})

	err = istioClient.ApplyVirtualService(ctx, ns, newVs)
	if err != nil {
		return fmt.Errorf("failed to update virtualservice: %w", err)
	}

	return nil
}
