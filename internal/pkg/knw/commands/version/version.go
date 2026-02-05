package version

import (
	"github.com/getground/knw/internal/pkg/knw/commands"
	"github.com/spf13/cobra"
)

// NewVersionCommand returns a new version command.
func NewVersionCommand(p *commands.Params) *cobra.Command {
	versionCmd := &cobra.Command{
		Use:   "version",
		Short: "Manage service versions",
	}
	versionCmd.AddCommand(NewVersionDeleteCommand(p))
	versionCmd.AddCommand(NewVersionMigrateCommand(p))
	versionCmd.AddCommand(NewVersionListCommand(p))
	return versionCmd
}
