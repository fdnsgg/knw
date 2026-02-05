package version

import (
	"testing"
	"time"

	"github.com/getground/knw/internal/pkg/knw/istio/mocks"
	testclient "k8s.io/client-go/kubernetes/fake"
	servingv1 "knative.dev/serving/pkg/apis/serving/v1"

	"gotest.tools/assert"
	clientservingv1 "knative.dev/client/pkg/serving/v1"
)

func TestDeleteNoWait(t *testing.T) {
	kn := clientservingv1.NewMockKnServiceClient(t)
	r := kn.Recorder()
	r.GetService("svc1", &servingv1.Service{
		Spec: servingv1.ServiceSpec{
			RouteSpec: servingv1.RouteSpec{
				Traffic: []servingv1.TrafficTarget{
					{RevisionName: "not-my-revision"},
				},
			},
		},
	}, nil)
	r.DeleteRevision("svc1-ver", time.Duration(0), nil)

	k8s := testclient.NewSimpleClientset()
	istio := &mocks.Client{}

	out, err := executeVersionCommand(kn, k8s, istio, "delete", "ver", "-s=svc1", "--namespace=namespace")
	assert.NilError(t, err)
	assert.Assert(t, out == "successfully deleted version ver for service svc1\n")
}

func TestDeleteWait(t *testing.T) {
	kn := clientservingv1.NewMockKnServiceClient(t)
	r := kn.Recorder()
	r.GetService("svc1", &servingv1.Service{
		Spec: servingv1.ServiceSpec{
			RouteSpec: servingv1.RouteSpec{
				Traffic: []servingv1.TrafficTarget{
					{RevisionName: "not-my-revision"},
				},
			},
		},
	}, nil)
	r.DeleteRevision("svc1-ver", time.Duration(10)*time.Second, nil)

	k8s := testclient.NewSimpleClientset()
	istio := &mocks.Client{}

	out, err := executeVersionCommand(kn, k8s, istio, "delete", "ver", "-s=svc1", "--wait", "--wait-timeout=10")
	assert.NilError(t, err)
	assert.Assert(t, out == "successfully deleted version ver for service svc1\n")
}
