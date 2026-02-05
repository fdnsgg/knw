package flags

import "github.com/spf13/cobra"

// Default wait timeout. 10 minutes.
const waitTimeoutDefault = 600

type WaitFlags struct {
	// TimeoutInSeconds is the wait timeout in seconds
	TimeoutInSeconds int
	// Wait denotes whether to wait for the operation to complete or not.
	Wait bool
}

// AddWaitFlags adds wait flags to the provided command.
func (f *WaitFlags) AddWaitFlags(command *cobra.Command) {
	command.Flags().IntVar(&f.TimeoutInSeconds, "wait-timeout", waitTimeoutDefault,
		"Duration in seconds to wait for the operation to complete.")
	command.Flags().BoolVar(&f.Wait, "wait", false,
		"Wait for the operation to complete before returning.")
}
