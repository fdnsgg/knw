package service

import (
	"context"
	"errors"
	"fmt"
	"io/ioutil"
	"strings"
	"time"

	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	clientservingv1 "knative.dev/client/pkg/serving/v1"

	"github.com/getground/knw/config"
	"github.com/getground/knw/internal/pkg/knutils"
	"github.com/getground/knw/internal/pkg/knw/commands"
	"github.com/getground/knw/internal/pkg/knw/flags"
	"github.com/spf13/cobra"
	servingv1 "knative.dev/serving/pkg/apis/serving/v1"
)

func NewServiceDeployCommand(p *commands.Params) *cobra.Command {
	var waitFlags flags.WaitFlags
	var file, version, image string
	var noPromote bool

	serviceDeployCommand := &cobra.Command{
		Use: "deploy SERVICE_NAME -f CONFIGURATION_FILE [-v VERSION] [-i IMAGE] " +
			"[--no-promote] [-n NAMESPACE] [--wait] [--wait-timeout WAIT_TIMEOUT]",
		Short: "deploy service",
		Example: `
	# Deploy a service in a specific namespace
	knw service deploy svc1 -f config.yml -v 1aedaf25 -i myimage:1aedaf25 --no-promote`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			if len(args) == 0 {
				return errors.New("insufficient arguments. service name must be provided")
			}
			service := args[0]

			cfg, err := getConfig(file, image)
			if err != nil {
				return err
			}

			ns, err := flags.GetNamespace(cmd)
			if err != nil {
				return err
			}
			if cfg.Metadata.Namespace != "" && ns == "" {
				ns = cfg.Metadata.Namespace
			}

			kn, err := p.NewServingClient(ns)
			if err != nil {
				return err
			}

			knsvc, err := buildKnService(kn, cfg, service, version, noPromote)
			if err != nil {
				return err
			}

			changed, err := kn.ApplyService(ctx, knsvc)
			if err != nil {
				return err
			}

			if !changed {
				fmt.Println("no changes made to service.")
				return nil
			}

			newRevision := knsvc.Spec.Template.ObjectMeta.Name
			if waitFlags.Wait || cfg.Service.ExtService != nil {
				err := knutils.WaitForRevision(kn, newRevision,
					time.Second*time.Duration(waitFlags.TimeoutInSeconds))
				if err != nil {
					return fmt.Errorf("error waiting for revision to be ready: %w", err)
				}
			}

			if cfg.Service.ExtService != nil {
				knsvc, err := kn.GetService(ctx, service)
				if err != nil {
					return fmt.Errorf("error getting service after deploy: %w", err)
				}
				var activeRevision string
				if *knsvc.Spec.RouteSpec.Traffic[0].LatestRevision {
					activeRevision = knsvc.Status.LatestCreatedRevisionName
				} else {
					activeRevision = knsvc.Spec.RouteSpec.Traffic[0].RevisionName
				}
				err = deployVirtualService(ctx, p, ns, activeRevision, cfg)
				if err != nil {
					return fmt.Errorf("failed to deploy virtual service: %w", err)
				}
			}

			version = strings.TrimPrefix(newRevision, service+"-")
			_, err = p.Output.Write([]byte(fmt.Sprintf(
				"successfully deployed version %s for service %s\n", version, service)))

			return err
		},
	}

	serviceDeployCommand.Flags().StringVarP(&file, "file", "f", "",
		"File containing the configuration of the service to deploy")
	serviceDeployCommand.Flags().StringVarP(&version, "version", "v", "",
		"Override the version name for the new revision. If not provided, will be based on the current generation.")
	serviceDeployCommand.Flags().StringVarP(&image, "image", "i", "",
		"Override the image for the new revision. If not provided, will use the image specified in the configuration file.")
	serviceDeployCommand.Flags().BoolVar(&noPromote, "no-promote", false,
		"If provided, the new revision will not be promoted on deployment.")
	flags.AddNamespaceFlags(serviceDeployCommand)
	waitFlags.AddWaitFlags(serviceDeployCommand)

	return serviceDeployCommand
}

func deployVirtualService(ctx context.Context, p *commands.Params, ns string, revision string, cfg *config.Config) error {
	kcli, err := p.NewK8sClient()
	if err != nil {
		return fmt.Errorf("error getting kubernetes client: %w", err)
	}
	kubeSvc, err := kcli.CoreV1().Services(ns).Get(ctx, revision, v1.GetOptions{})
	if err != nil {
		return fmt.Errorf("error getting kubernetes service: %w", err)
	}
	var portName string
	var portNo int32
	if cfg.Service.ServiceType == config.ServiceTypeGrpc {
		portName = "http2"
	} else {
		portName = "http"
	}
	for _, port := range kubeSvc.Spec.Ports {
		if port.Name == portName {
			portNo = port.Port
		}
	}
	vs := cfg.Service.ExtService.BuildVirtualService(&config.Destination{
		Name:      cfg.Metadata.Name,
		Namespace: ns,
		Revision:  revision,
		Port:      portNo,
	})
	istioCli, err := p.NewIstioClient()
	if err != nil {
		return fmt.Errorf("error getting istio service: %w", err)
	}
	return istioCli.ApplyVirtualService(ctx, ns, vs)
}

func buildKnService(kn clientservingv1.KnServingClient, cfg *config.Config, serviceName string,
	version string, noPromote bool) (*servingv1.Service, error) {
	ctx := context.Background()

	var baseRevision *servingv1.Revision

	existingService, err := kn.GetService(ctx, serviceName)
	if err == nil { // service exists
		baseRevision, err = knutils.GetBaseRevision(kn, serviceName)
		if err != nil {
			return nil, err
		}
	}

	var revisionName string
	if version != "" {
		revisionName = fmt.Sprintf("%s-%s", serviceName, version)
	} else {
		generation := int64(1)
		if baseRevision != nil {
			generation = baseRevision.Generation + 1
		}
		revisionName = fmt.Sprintf("%s-%05d", serviceName, generation)
	}

	serviceSpec := cfg.BuildKnService(revisionName)
	fullTraffic := int64(100)
	serviceSpec.Spec.RouteSpec.Traffic = []servingv1.TrafficTarget{
		{
			RevisionName: revisionName,
			Percent:      &fullTraffic,
		},
	}

	if existingService != nil && noPromote {
		serviceSpec.Spec.RouteSpec = servingv1.RouteSpec{
			Traffic: []servingv1.TrafficTarget{
				{
					RevisionName: baseRevision.Name,
					Percent:      &fullTraffic,
				},
			},
		}
	}
	return serviceSpec, nil
}

func getConfig(filepath string, image string) (*config.Config, error) {
	if filepath == "" {
		return nil, errors.New("invalid usage. a configuration file must be provided")
	}

	b, err := ioutil.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read configuration file: %w", err)
	}
	cfg, err := config.Parse(b)
	if err != nil {
		return nil, fmt.Errorf("failed to parse configuration file: %w", err)
	}

	if image != "" {
		cfg.Service.Image = image
	}

	err = cfg.Validate()
	if err != nil {
		return nil, fmt.Errorf("configuration file validation failed: %w", err)
	}

	return cfg, err
}
