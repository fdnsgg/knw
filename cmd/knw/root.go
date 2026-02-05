package knw

import (
	"fmt"
	"os"

	"github.com/getground/knw/internal/pkg/knw/commands"
	"github.com/getground/knw/internal/pkg/knw/commands/service"
	"github.com/getground/knw/internal/pkg/knw/commands/version"
	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "knw",
	Short: "CLI to manage and deploy knative applications running on kubernetes",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	p := &commands.Params{
		Output: os.Stdout,
	} // todo: allow overrides
	rootCmd.AddCommand(service.NewServiceCommand(p))
	rootCmd.AddCommand(version.NewVersionCommand(p))
}
