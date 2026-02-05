package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/mock"

	"github.com/getground/knw/internal/pkg/knw/istio/mocks"
	"gotest.tools/assert"
	_ "k8s.io/apimachinery/pkg/runtime/serializer/json"
	testclient "k8s.io/client-go/kubernetes/fake"
	clientservingv1 "knative.dev/client/pkg/serving/v1"
)

func TestDeleteNoWait(t *testing.T) {
	kn := clientservingv1.NewMockKnServiceClient(t)
	r := kn.Recorder()
	r.DeleteService("svc1", time.Duration(0), nil)
	k8s := testclient.NewSimpleClientset()
	istio := &mocks.Client{}
	istio.On("VirtualServiceExists", mock.Anything, "namespace", "svc1").
		Return(false)

	out, err := executeServiceCommand(kn, k8s, istio, "delete", "svc1", "--namespace=namespace")
	assert.NilError(t, err)
	assert.Assert(t, out == "successfully deleted service svc1\n")
}

func TestDeleteWait(t *testing.T) {
	kn := clientservingv1.NewMockKnServiceClient(t)
	r := kn.Recorder()
	r.DeleteService("svc1", time.Duration(10)*time.Second, nil)
	k8s := testclient.NewSimpleClientset()
	istio := &mocks.Client{}
	istio.On("VirtualServiceExists", mock.Anything, "default", "svc1").
		Return(false)

	out, err := executeServiceCommand(kn, k8s, istio, "delete", "svc1", "--wait", "--wait-timeout=10")
	assert.NilError(t, err)
	assert.Assert(t, out == "successfully deleted service svc1\n")
}
