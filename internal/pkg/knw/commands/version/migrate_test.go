package version

import (
	"errors"
	"testing"

	"github.com/getground/knw/internal/pkg/knw/istio/mocks"
	"github.com/stretchr/testify/mock"
	testclient "k8s.io/client-go/kubernetes/fake"

	"gotest.tools/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientservingv1 "knative.dev/client/pkg/serving/v1"
	servingv1 "knative.dev/serving/pkg/apis/serving/v1"
)

func TestMigrate(t *testing.T) {
	kn := clientservingv1.NewMockKnServiceClient(t)
	r := kn.Recorder()
	r.GetRevision("svc1-ver", &servingv1.Revision{ObjectMeta: metav1.ObjectMeta{Name: "svc1-ver"}}, nil)
	r.GetService("svc1", &servingv1.Service{}, nil)
	pct := int64(100)
	r.UpdateService(&servingv1.Service{
		Spec: servingv1.ServiceSpec{
			RouteSpec: servingv1.RouteSpec{
				Traffic: []servingv1.TrafficTarget{
					{
						RevisionName: "svc1-ver",
						Percent:      &pct,
					},
				},
			},
		},
	}, true, nil)

	k8s := testclient.NewSimpleClientset()
	istio := &mocks.Client{}
	istio.On("VirtualServiceExists", mock.Anything, "default", "svc1").
		Return(false)

	out, err := executeVersionCommand(kn, k8s, istio, "migrate", "ver", "-s=svc1")
	assert.NilError(t, err)
	assert.Assert(t, out == "successfully migrated traffic to version ver for service svc1\n")
}

func TestMigrateVersionDoesNotExist(t *testing.T) {
	kn := clientservingv1.NewMockKnServiceClient(t)
	r := kn.Recorder()
	r.GetRevision("svc1-ver", nil, errors.New("not found"))

	k8s := testclient.NewSimpleClientset()
	istio := &mocks.Client{}

	_, err := executeVersionCommand(kn, k8s, istio, "migrate", "ver", "-s=svc1")
	assert.Assert(t, err != nil)
}
