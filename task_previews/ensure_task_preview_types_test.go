package task_previews

import (
	"bytes"
	"encoding/gob"
	"testing"
)

func TestEnsureTaskPreviewArgsV1NewFieldsRoundTrip(t *testing.T) {
	in := EnsureTaskPreviewArgsV1{
		TaskID:                "t1",
		CloudAccountID:        "c1",
		Region:                "us-east-1",
		GoArch:                "amd64",
		GoOS:                  "linux",
		ServiceName:           "web-1a2b3c4d",
		ServiceType:           ServiceTypeWebService,
		ProductionServiceName: "api",
	}

	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(in); err != nil {
		t.Fatalf("gob encode: %v", err)
	}
	var out EnsureTaskPreviewArgsV1
	if err := gob.NewDecoder(&buf).Decode(&out); err != nil {
		t.Fatalf("gob decode: %v", err)
	}
	if out != in {
		t.Fatalf("got %+v, want %+v", out, in)
	}
}

func TestEnsureTaskPreviewReplyV1NewFieldsRoundTrip(t *testing.T) {
	in := EnsureTaskPreviewReplyV1{
		PreviewID:          "p1",
		ExistingDistID:     "d1",
		ExistingDomain:     "d1.cloudfront.net",
		DeploymentName:     "api",
		EcrRepositoryUri:   "ecr",
		AlbSecurityGroupId: "sg",
		TargetGroupArn:     "tg",
		ListenerArnPort80:  "listener",
		LoadBalancerArn:    "lb",
		LoadBalancerDns:    "lb.dns",
		EcsServiceArn:      "ecs",
		Hostname:           "api-k3m9qz.x7f2q9.deploymentpreview.com",
		CertificateDomain:  "*.x7f2q9.deploymentpreview.com",
	}

	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(in); err != nil {
		t.Fatalf("gob encode: %v", err)
	}
	var out EnsureTaskPreviewReplyV1
	if err := gob.NewDecoder(&buf).Decode(&out); err != nil {
		t.Fatalf("gob decode: %v", err)
	}
	if out != in {
		t.Fatalf("got %+v, want %+v", out, in)
	}
}

// ensureTaskPreviewArgsV1WithoutProductionServiceName mirrors an older
// EnsureTaskPreviewArgsV1 shape (runner predating ProductionServiceName).
type ensureTaskPreviewArgsV1WithoutProductionServiceName struct {
	TaskID         string
	CloudAccountID string
	Region         string
	GoArch         string
	GoOS           string
	ServiceName    string
	ServiceType    string
}

func TestEnsureTaskPreviewArgsV1WithoutProductionServiceNameDecodesEmpty(t *testing.T) {
	in := ensureTaskPreviewArgsV1WithoutProductionServiceName{
		TaskID:         "t1",
		CloudAccountID: "c1",
		Region:         "us-east-1",
		GoArch:         "amd64",
		GoOS:           "linux",
		ServiceName:    "web-1a2b3c4d",
		ServiceType:    ServiceTypeWebService,
	}

	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(in); err != nil {
		t.Fatalf("gob encode: %v", err)
	}
	var out EnsureTaskPreviewArgsV1
	if err := gob.NewDecoder(&buf).Decode(&out); err != nil {
		t.Fatalf("gob decode: %v", err)
	}
	if out.ProductionServiceName != "" {
		t.Fatalf("ProductionServiceName = %q, want empty", out.ProductionServiceName)
	}
	if out.TaskID != in.TaskID || out.ServiceName != in.ServiceName || out.ServiceType != in.ServiceType {
		t.Fatalf("got %+v, want fields from %+v intact", out, in)
	}
}

// ensureTaskPreviewReplyV1WithoutDomainFields mirrors an older
// EnsureTaskPreviewReplyV1 shape (deployment-server predating preview
// hostnames and certificates).
type ensureTaskPreviewReplyV1WithoutDomainFields struct {
	PreviewID          string
	ExistingDistID     string
	ExistingDomain     string
	DeploymentName     string
	EcrRepositoryUri   string
	AlbSecurityGroupId string
	TargetGroupArn     string
	ListenerArnPort80  string
	LoadBalancerArn    string
	LoadBalancerDns    string
	EcsServiceArn      string
}

func TestEnsureTaskPreviewReplyV1WithoutDomainFieldsDecodesEmpty(t *testing.T) {
	in := ensureTaskPreviewReplyV1WithoutDomainFields{
		PreviewID:          "p1",
		ExistingDistID:     "d1",
		ExistingDomain:     "d1.cloudfront.net",
		DeploymentName:     "api",
		EcrRepositoryUri:   "ecr",
		AlbSecurityGroupId: "sg",
		TargetGroupArn:     "tg",
		ListenerArnPort80:  "listener",
		LoadBalancerArn:    "lb",
		LoadBalancerDns:    "lb.dns",
		EcsServiceArn:      "ecs",
	}

	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(in); err != nil {
		t.Fatalf("gob encode: %v", err)
	}
	var out EnsureTaskPreviewReplyV1
	if err := gob.NewDecoder(&buf).Decode(&out); err != nil {
		t.Fatalf("gob decode: %v", err)
	}
	if out.Hostname != "" || out.CertificateDomain != "" {
		t.Fatalf("got Hostname=%q CertificateDomain=%q, want both empty", out.Hostname, out.CertificateDomain)
	}
	if out.PreviewID != in.PreviewID || out.DeploymentName != in.DeploymentName || out.EcsServiceArn != in.EcsServiceArn {
		t.Fatalf("got %+v, want fields from %+v intact", out, in)
	}
}
