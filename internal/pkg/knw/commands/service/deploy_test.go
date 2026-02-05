package service

import (
	"errors"
	"io/ioutil"
	servingv1 "knative.dev/serving/pkg/apis/serving/v1"
	"os"
	"testing"

	"github.com/getground/knw/internal/pkg/knw/istio/mocks"
	testclient "k8s.io/client-go/kubernetes/fake"

	"github.com/getground/knw/config"
	"gotest.tools/assert"
	clientservingv1 "knative.dev/client/pkg/serving/v1"
)

var testConfig = `
metadata:
  name: svc1
service:
  image: gcr.io/knative-samples/knative-route-demo:blue
  serviceType: http
  port: 8080
  serviceAccount:
    secretKey: service-account
    mountPath: /secrets/
  cloudSqlProxy:
    instanceName: instance
  autoscaling:
    minScale: 1
    maxScale: 4
    window: 1h
  env:
    - name: ENV
      value: "staging"
`

func TestDeploy(t *testing.T) {
	kn := clientservingv1.NewMockKnServiceClient(t)
	r := kn.Recorder()

	svc, err := config.Parse([]byte(testConfig))
	assert.NilError(t, err)

	tmpfile, err := ioutil.TempFile("", "config.yml")
	assert.NilError(t, err)
	defer os.Remove(tmpfile.Name())
	_, err = tmpfile.Write([]byte(testConfig))
	assert.NilError(t, err)

	knsvc := svc.BuildKnService("svc1-00001")
	fullTraffic := int64(100)
	knsvc.Spec.RouteSpec.Traffic = []servingv1.TrafficTarget{
		{
			RevisionName: "svc1-00001",
			Percent:      &fullTraffic,
		},
	}

	r.ApplyService(knsvc, true, nil)
	r.GetService("svc1", nil, errors.New("not found"))

	k8s := testclient.NewSimpleClientset()
	istio := &mocks.Client{}

	out, err := executeServiceCommand(kn, k8s, istio, "deploy", "svc1", "--file="+tmpfile.Name())
	assert.NilError(t, err)
	assert.Equal(t, out, "successfully deployed version 00001 for service svc1\n")
}

func TestDeployOverrideVersion(t *testing.T) {
	kn := clientservingv1.NewMockKnServiceClient(t)
	r := kn.Recorder()

	svc, err := config.Parse([]byte(testConfig))
	assert.NilError(t, err)

	tmpfile, err := ioutil.TempFile("", "config.yml")
	assert.NilError(t, err)
	defer os.Remove(tmpfile.Name())
	_, err = tmpfile.Write([]byte(testConfig))
	assert.NilError(t, err)

	knsvc := svc.BuildKnService("svc1-test")
	fullTraffic := int64(100)
	knsvc.Spec.RouteSpec.Traffic = []servingv1.TrafficTarget{
		{
			RevisionName: "svc1-test",
			Percent:      &fullTraffic,
		},
	}

	r.ApplyService(knsvc, true, nil)
	r.GetService("svc1", nil, errors.New("not found"))

	k8s := testclient.NewSimpleClientset()
	istio := &mocks.Client{}

	out, err := executeServiceCommand(kn, k8s, istio, "deploy", "svc1", "--version=test", "--file="+tmpfile.Name())
	assert.NilError(t, err)
	assert.Equal(t, out, "successfully deployed version test for service svc1\n")
}
