package flags

import "github.com/spf13/cobra"

const (
	flagNameNamespace     = "namespace"
	flagNameAllNamespaces = "all-namespaces"
)

// AddNamespaceFlags adds the --namespace flag.
func AddNamespaceFlags(cmd *cobra.Command) {
	cmd.Flags().StringP(flagNameNamespace, "n", "default", "The namespace to execute the operation in.")
}

// GetNamespace gets the namespace indicated by the --namespace flag.
func GetNamespace(cmd *cobra.Command) (string, error) {
	ns, err := cmd.Flags().GetString(flagNameNamespace)
	if err != nil {
		return "", err
	}
	return ns, nil
}

// AddAllNameSpacesFlags adds the --all-namespaces flag.
func AddAllNamespacesFlags(command *cobra.Command) {
	command.Flags().BoolP(flagNameAllNamespaces, "A", false, "If present, execute the operation in all namespaces.")
}

// GetAllNamespaces gets the value indicated by the --all-namespaces flag.
func GetAllNamespaces(cmd *cobra.Command) (bool, error) {
	ns, err := cmd.Flags().GetBool(flagNameAllNamespaces)
	if err != nil {
		return false, err
	}
	return ns, nil
}
