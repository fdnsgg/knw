package version

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/getground/knw/internal/pkg/knw/commands"
	"github.com/getground/knw/internal/pkg/knw/flags"
	"github.com/spf13/cobra"
)

// NewVersionDeleteCommand returns a version delete command
func NewVersionDeleteCommand(p *commands.Params) *cobra.Command {
	var waitFlags flags.WaitFlags

	versionDeleteCommand := &cobra.Command{
		Use:   "delete VERSION -s SERVICE_NAME [-n NAMESPACE]",
		Short: "Delete version",
		Long: `
	Delete a version of the given service. Note that the corresponding 
	knative revision name will be in the format <SERVICE_NAME>-<VERSION>.`,
		Example: `
	# Delete a version of svc1 in default namespace
	knw version delete version1 -s svc1

	# Delete a version of svc1 in a specific namespace
	knw version delete version1 -s svc1 -n services`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return errors.New("insufficient arguments. version must be provided")
			}
			version := args[0]

			ns, err := flags.GetNamespace(cmd)
			if err != nil {
				return err
			}

			svc, err := cmd.Flags().GetString("service")
			if err != nil {
				return err
			}
			if svc == "" {
				return errors.New("invalid usage. service must be specified")
			}

			kn, err := p.NewServingClient(ns)
			if err != nil {
				return err
			}

			ctx := context.Background()
			ksvc, err := kn.GetService(ctx, svc)
			if err != nil {
				return fmt.Errorf("failed to get service: %w", err)
			}
			for _, t := range ksvc.Spec.RouteSpec.Traffic {
				if t.RevisionName == fmt.Sprintf("%s-%s", svc, version) {
					return errors.New("unable to delete current active revision")
				}
			}

			timeout := time.Duration(0)
			if waitFlags.Wait {
				timeout = time.Duration(waitFlags.TimeoutInSeconds) * time.Second
			}

			if err = kn.DeleteRevision(ctx, fmt.Sprintf("%s-%s", svc, version), timeout); err != nil {
				return err
			}

			_, err = p.Output.Write([]byte(fmt.Sprintf("successfully deleted version %s for service %s\n", version, svc)))
			return err
		},
	}

	waitFlags.AddWaitFlags(versionDeleteCommand)
	flags.AddNamespaceFlags(versionDeleteCommand)
	versionDeleteCommand.Flags().StringP("service", "s", "", "service to delete version from")

	return versionDeleteCommand
}
