package knutils

import (
	"context"
	"errors"
	"fmt"
	"time"

	"knative.dev/pkg/apis"

	clientservingv1 "knative.dev/client/pkg/serving/v1"
	duckv1 "knative.dev/pkg/apis/duck/v1"
	servingv1 "knative.dev/serving/pkg/apis/serving/v1"
)

// GetBaseRevision gets the base revision for the provided service (name).
func GetBaseRevision(kn clientservingv1.KnServingClient, svcName string) (*servingv1.Revision, error) {
	ctx := context.Background()

	svc, err := kn.GetService(ctx, svcName)
	if err != nil {
		return nil, err
	}
	return kn.GetBaseRevision(ctx, svc)
}

// WaitForRevision waits for a revision to be ready
func WaitForRevision(kn clientservingv1.KnServingClient, revisionName string, timeoutDuration time.Duration) error {
	timeout := time.After(timeoutDuration)
	ticker := time.Tick(time.Second)
	for {
		select {
		// Got a timeout! fail with a timeout error
		case <-timeout:
			return errors.New("timed out waiting for revision to be ready")
		// Got a tick, we should check on checkSomething()
		case <-ticker:
			revision, err := kn.GetRevision(context.Background(), revisionName)
			if err != nil {
				return err
			}

			fmt.Println(revision.Status.Conditions)
			if ReadyCondition(revision.Status.Conditions) == "True" {
				return nil
			}
		}
	}
}

// ReadyCondition checks the given conditions for the revision ready status.
func ReadyCondition(conditions duckv1.Conditions) string {
	for _, condition := range conditions {
		if condition.Type == apis.ConditionReady {
			return string(condition.Status)
		}
	}
	return "<unknown>"
}
