package version

import (
	"context"
	"errors"
	"github.com/getground/knw/internal/pkg/knw/commands"
	"github.com/getground/knw/internal/pkg/knw/flags"
	"github.com/spf13/cobra"
	metav1beta1 "k8s.io/apimachinery/pkg/apis/meta/v1beta1"
	"k8s.io/apimachinery/pkg/runtime"
	hprinters "knative.dev/client/pkg/printers"
	v1 "knative.dev/client/pkg/serving/v1"
	"knative.dev/serving/pkg/apis/serving"
	servingv1 "knative.dev/serving/pkg/apis/serving/v1"
	"os"
	"sort"
	"strconv"
	"strings"
)

const (
	revisionTrafficAnnotation = "client.knative.dev/traffic"
	revisionTagsAnnotation    = "client.knative.dev/tags"
)

const ListColumnMaxLength = 50

// NewVersionListCommand returns a version list command
func NewVersionListCommand(p *commands.Params) *cobra.Command {
	versionListCommand := &cobra.Command{
		Use:   "list -s SERVICE_NAME [-n NAMESPACE] [--versions-only]",
		Short: "List versions for a service",
		Long: `
	List versions of the given service. Note that the corresponding.`,
		Example: `
	# List all versions of svc1 in namespace namespace
	knw version list -s svc1 -n namespace

	# List all versions of svc1 in namespace namespace, showing versions only (no service prefix).
	knw version list -s svc1 -n namespace --version-only`,
		RunE: func(cmd *cobra.Command, args []string) error {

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

			versionsOnly, err := cmd.Flags().GetBool("version-only")
			if err != nil {
				return err
			}

			noHeaders, err := cmd.Flags().GetBool("no-headers")
			if err != nil {
				return err
			}

			printer := hprinters.NewTablePrinter(hprinters.PrintOptions{AllNamespaces: false, NoHeaders: noHeaders})
			revisionListHandler(printer)

			kn, err := p.NewServingClient(ns)
			if err != nil {
				return err
			}

			ctx := context.Background()

			revisions, err := kn.ListRevisions(ctx, v1.WithService(svc))
			if err != nil {
				return err
			}
			sortRevisions(revisions)

			for i, revision := range revisions.Items {
				if versionsOnly {
					revisions.Items[i].Name = strings.TrimPrefix(revision.Name, svc+"-")
				}
			}
			err = printer.PrintObj(revisions, os.Stdout)
			return err
		},
	}

	flags.AddNamespaceFlags(versionListCommand)
	versionListCommand.Flags().StringP("service", "s", "", "service to delete version from")
	versionListCommand.Flags().BoolP("no-headers", "H", false, "include headers")
	versionListCommand.Flags().BoolP("version-only", "V", false, "print version name only")

	return versionListCommand
}

func revisionListHandler(h hprinters.PrintHandler) {
	RevisionColumnDefinitions := []metav1beta1.TableColumnDefinition{
		{Name: "Name", Type: "string", Description: "Name of the revision.", Priority: 1},
		{Name: "Traffic", Type: "string", Description: "Percentage of traffic assigned to this revision.", Priority: 1},
		{Name: "Tags", Type: "string", Description: "Set of tags assigned to this revision.", Priority: 1},
		{Name: "Generation", Type: "string", Description: "Generation of the revision", Priority: 1},
		{Name: "Age", Type: "string", Description: "Age of the revision.", Priority: 1},
		{Name: "Conditions", Type: "string", Description: "Conditions describing statuses of the revision.", Priority: 1},
		{Name: "Ready", Type: "string", Description: "Ready condition status of the revision.", Priority: 1},
		{Name: "Reason", Type: "string", Description: "Reason for non-ready condition of the revision.", Priority: 1},
	}
	h.TableHandler(RevisionColumnDefinitions, printRevision)
	h.TableHandler(RevisionColumnDefinitions, printRevisionList)
}

// printRevisionList populates the Knative revision list table rows
func printRevisionList(revisionList *servingv1.RevisionList, options hprinters.PrintOptions) ([]metav1beta1.TableRow, error) {

	rows := make([]metav1beta1.TableRow, 0, len(revisionList.Items))
	for i := range revisionList.Items {
		rev := &revisionList.Items[i]
		r, err := printRevision(rev, options)
		if err != nil {
			return nil, err
		}
		rows = append(rows, r...)
	}
	return rows, nil
}

// printRevision populates the Knative revision table rows
func printRevision(revision *servingv1.Revision, options hprinters.PrintOptions) ([]metav1beta1.TableRow, error) {
	name := revision.Name
	traffic := revision.Annotations[revisionTrafficAnnotation]
	tags := revision.Annotations[revisionTagsAnnotation]
	generation := revision.Labels[serving.ConfigurationGenerationLabelKey]
	age := commands.TranslateTimestampSince(revision.CreationTimestamp)
	conditions := commands.ConditionsValue(revision.Status.Conditions)
	ready := commands.ReadyCondition(revision.Status.Conditions)
	reason := commands.NonReadyConditionReason(revision.Status.Conditions)
	row := metav1beta1.TableRow{
		Object: runtime.RawExtension{Object: revision},
	}

	// Namespace is first column for "-A"
	if options.AllNamespaces {
		row.Cells = append(row.Cells, trunc(revision.Namespace))
	}

	row.Cells = append(row.Cells,
		trunc(name),
		trunc(traffic),
		trunc(tags),
		trunc(generation),
		trunc(age),
		trunc(conditions),
		trunc(ready),
		trunc(reason))
	return []metav1beta1.TableRow{row}, nil
}

func trunc(txt string) string {
	if len(txt) <= ListColumnMaxLength {
		return txt
	}
	return txt[:ListColumnMaxLength-4] + " ..."
}

// sortRevisions sorts revisions by namespace, service, generation and name (in this order)
func sortRevisions(revisionList *servingv1.RevisionList) {
	// sort revisionList by configuration generation key
	sort.SliceStable(revisionList.Items, revisionListSortFunc(revisionList))
}

// revisionListSortFunc sorts by namespace, service,  generation and name
func revisionListSortFunc(revisionList *servingv1.RevisionList) func(i int, j int) bool {
	return func(i, j int) bool {
		a := revisionList.Items[i]
		b := revisionList.Items[j]

		// By Namespace
		aNamespace := a.Namespace
		bNamespace := b.Namespace
		if aNamespace != bNamespace {
			return aNamespace < bNamespace
		}

		// By Service
		aService := a.Labels[serving.ServiceLabelKey]
		bService := b.Labels[serving.ServiceLabelKey]

		if aService != bService {
			return aService < bService
		}

		// By Generation
		// Convert configuration generation key from string to int for avoiding string comparison.
		agen, err := strconv.Atoi(a.Labels[serving.ConfigurationGenerationLabelKey])
		if err != nil {
			return a.Name < b.Name
		}
		bgen, err := strconv.Atoi(b.Labels[serving.ConfigurationGenerationLabelKey])
		if err != nil {
			return a.Name < b.Name
		}

		if agen != bgen {
			return agen > bgen
		}
		return a.Name < b.Name
	}
}
