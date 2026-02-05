package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/getground/knw/internal/pkg/knw/commands"
	"github.com/getground/knw/internal/pkg/knw/flags"
	"github.com/spf13/cobra"
)

// NewServiceDeleteCommand returns a service delete command
func NewServiceDeleteCommand(p *commands.Params) *cobra.Command {
	var waitFlags flags.WaitFlags

	serviceDeleteCommand := &cobra.Command{
		Use:   "delete SERVICE_NAME [-n NAMESPACE]",
		Short: "Delete services",
		Example: `
	# Delete a service in default namespace
	knw service delete svc1

	# Delete a service in a specific namespace
	knw service delete svc1 -n services`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return errors.New("insufficient arguments. service must be provided")
			}
			service := args[0]

			ns, err := flags.GetNamespace(cmd)
			if err != nil {
				return err
			}

			kn, err := p.NewServingClient(ns)
			if err != nil {
				return err
			}

			ctx := context.Background()
			timeout := time.Duration(0)
			if waitFlags.Wait {
				timeout = time.Duration(waitFlags.TimeoutInSeconds) * time.Second
			}

			if err = kn.DeleteService(ctx, service, timeout); err != nil {
				return err
			}

			istioClient, err := p.NewIstioClient()
			if err != nil {
				return fmt.Errorf("failed to get istio client: %w", err)
			}

			if istioClient.VirtualServiceExists(ctx, ns, service) {
				err = istioClient.DeleteVirtualService(ctx, ns, service)
				if err != nil {
					return fmt.Errorf("failed to delete virtual service: %w", err)
				}
			}

			_, err = p.Output.Write([]byte(fmt.Sprintf("successfully deleted service %s\n", service)))
			return err
		},
	}

	waitFlags.AddWaitFlags(serviceDeleteCommand)
	flags.AddNamespaceFlags(serviceDeleteCommand)
	return serviceDeleteCommand
}
