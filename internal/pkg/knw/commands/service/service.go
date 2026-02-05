package service

import (
	"github.com/getground/knw/internal/pkg/knw/commands"
	"github.com/spf13/cobra"
)

// NewServiceCommand returns a new service command.
func NewServiceCommand(p *commands.Params) *cobra.Command {
	serviceCmd := &cobra.Command{
		Use:   "service",
		Short: "Manage services",
	}
	serviceCmd.AddCommand(NewServiceDeleteCommand(p))
	serviceCmd.AddCommand(NewServiceDeployCommand(p))
	return serviceCmd
}
