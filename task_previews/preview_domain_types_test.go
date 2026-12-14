package task_previews

import (
	"bytes"
	"encoding/gob"
	"strings"
	"testing"
)

// domainOfBytes returns a dot-separated name of exactly n bytes (excluding
// any trailing dot), made of labels of at most 63 bytes each.
func domainOfBytes(n int) string {
	var labels []string
	remaining := n
	for remaining > 0 {
		if len(labels) > 0 {
			remaining-- // account for the separating dot
		}
		labelLen := MaxPreviewHostnameLabelBytes
		if labelLen > remaining {
			labelLen = remaining
		}
		labels = append(labels, strings.Repeat("a", labelLen))
		remaining -= labelLen
	}
	return strings.Join(labels, ".")
}

func TestReportPreviewCertificateArgsV1RoundTrip(t *testing.T) {
	in := ReportPreviewCertificateArgsV1{
		TaskID:            "t1",
		JobID:             "j1",
		CertificateDomain: "*.x7f2q9.deploymentpreview.com",
		ValidationName:    "_abc123.x7f2q9.deploymentpreview.com.",
		ValidationValue:   "_def456.acm-validations.aws.",
	}

	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(in); err != nil {
		t.Fatalf("gob encode: %v", err)
	}
	var out ReportPreviewCertificateArgsV1
	if err := gob.NewDecoder(&buf).Decode(&out); err != nil {
		t.Fatalf("gob decode: %v", err)
	}
	if out != in {
		t.Fatalf("got %+v, want %+v", out, in)
	}
}

func TestReportPreviewCertificateReplyV1RoundTrip(t *testing.T) {
	in := ReportPreviewCertificateReplyV1{Written: true}
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(in); err != nil {
		t.Fatalf("gob encode: %v", err)
	}
	var out ReportPreviewCertificateReplyV1
	if err := gob.NewDecoder(&buf).Decode(&out); err != nil {
		t.Fatalf("gob decode: %v", err)
	}
	if out != in {
		t.Fatalf("got %+v, want %+v", out, in)
	}
}

func TestReportPreviewHostnameArgsV1RoundTrip(t *testing.T) {
	in := ReportPreviewHostnameArgsV1{
		TaskID:             "t1",
		JobID:              "j1",
		PreviewID:          "p1",
		Hostname:           "api-k3m9qz.x7f2q9.deploymentpreview.com",
		DistributionDomain: "d123456789abcd.cloudfront.net",
	}

	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(in); err != nil {
		t.Fatalf("gob encode: %v", err)
	}
	var out ReportPreviewHostnameArgsV1
	if err := gob.NewDecoder(&buf).Decode(&out); err != nil {
		t.Fatalf("gob decode: %v", err)
	}
	if out != in {
		t.Fatalf("got %+v, want %+v", out, in)
	}
}

func TestReportPreviewHostnameReplyV1RoundTrip(t *testing.T) {
	in := ReportPreviewHostnameReplyV1{Written: true}
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(in); err != nil {
		t.Fatalf("gob encode: %v", err)
	}
	var out ReportPreviewHostnameReplyV1
	if err := gob.NewDecoder(&buf).Decode(&out); err != nil {
		t.Fatalf("gob decode: %v", err)
	}
	if out != in {
		t.Fatalf("got %+v, want %+v", out, in)
	}
}

func TestReportPreviewCertificateArgsV1Validate(t *testing.T) {
	valid := func() ReportPreviewCertificateArgsV1 {
		return ReportPreviewCertificateArgsV1{
			TaskID:            "t",
			JobID:             "j",
			CertificateDomain: "*.x7f2q9.deploymentpreview.com",
			ValidationName:    "_abc.x7f2q9.deploymentpreview.com.",
			ValidationValue:   "_def.acm-validations.aws.",
		}
	}
	nameAtLimit := domainOfBytes(MaxPreviewHostnameBytes)
	nameOverLimit := domainOfBytes(MaxPreviewHostnameBytes + 1)
	labelOverLimit := strings.Repeat("a", MaxPreviewHostnameLabelBytes+1)

	cases := []struct {
		name    string
		args    ReportPreviewCertificateArgsV1
		wantErr string
	}{
		{name: "valid", args: valid()},
		{name: "empty task id", args: func() ReportPreviewCertificateArgsV1 { a := valid(); a.TaskID = ""; return a }(), wantErr: "task id is required"},
		{name: "empty job id", args: func() ReportPreviewCertificateArgsV1 { a := valid(); a.JobID = ""; return a }(), wantErr: "job id is required"},
		{name: "empty certificate domain", args: func() ReportPreviewCertificateArgsV1 { a := valid(); a.CertificateDomain = ""; return a }(), wantErr: "certificate domain is required"},
		{name: "certificate domain at limit", args: func() ReportPreviewCertificateArgsV1 { a := valid(); a.CertificateDomain = nameAtLimit; return a }()},
		{name: "certificate domain with trailing dot at limit", args: func() ReportPreviewCertificateArgsV1 { a := valid(); a.CertificateDomain = nameAtLimit + "."; return a }()},
		{name: "certificate domain over limit", args: func() ReportPreviewCertificateArgsV1 { a := valid(); a.CertificateDomain = nameOverLimit; return a }(), wantErr: "certificate domain is longer than 253 bytes"},
		{name: "certificate domain label over limit", args: func() ReportPreviewCertificateArgsV1 { a := valid(); a.CertificateDomain = labelOverLimit; return a }(), wantErr: "a certificate domain label is longer than 63 bytes"},
		{name: "empty validation name", args: func() ReportPreviewCertificateArgsV1 { a := valid(); a.ValidationName = ""; return a }(), wantErr: "validation name is required"},
		{name: "validation name at limit", args: func() ReportPreviewCertificateArgsV1 { a := valid(); a.ValidationName = nameAtLimit; return a }()},
		{name: "validation name over limit", args: func() ReportPreviewCertificateArgsV1 { a := valid(); a.ValidationName = nameOverLimit; return a }(), wantErr: "validation name is longer than 253 bytes"},
		{name: "validation name label over limit", args: func() ReportPreviewCertificateArgsV1 { a := valid(); a.ValidationName = labelOverLimit; return a }(), wantErr: "a validation name label is longer than 63 bytes"},
		{name: "empty validation value", args: func() ReportPreviewCertificateArgsV1 { a := valid(); a.ValidationValue = ""; return a }(), wantErr: "validation value is required"},
		{name: "validation value at limit", args: func() ReportPreviewCertificateArgsV1 { a := valid(); a.ValidationValue = nameAtLimit; return a }()},
		{name: "validation value over limit", args: func() ReportPreviewCertificateArgsV1 { a := valid(); a.ValidationValue = nameOverLimit; return a }(), wantErr: "validation value is longer than 253 bytes"},
		{name: "validation value label over limit", args: func() ReportPreviewCertificateArgsV1 { a := valid(); a.ValidationValue = labelOverLimit; return a }(), wantErr: "a validation value label is longer than 63 bytes"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.args.Validate()
			if c.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v; want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate() = nil; want error %q", c.wantErr)
			}
			if err.Error() != c.wantErr {
				t.Fatalf("Validate() = %q; want %q", err.Error(), c.wantErr)
			}
		})
	}
}

func TestReportOrganizationPreviewCertificateArgsV1Validate(t *testing.T) {
	valid := func() ReportOrganizationPreviewCertificateArgsV1 {
		return ReportOrganizationPreviewCertificateArgsV1{
			JobID:             "j",
			CertificateDomain: "*.x7f2q9.deploymentpreview.com",
			ValidationName:    "_abc.x7f2q9.deploymentpreview.com.",
			ValidationValue:   "_def.acm-validations.aws.",
		}
	}
	nameOverLimit := domainOfBytes(MaxPreviewHostnameBytes + 1)
	labelOverLimit := strings.Repeat("a", MaxPreviewHostnameLabelBytes+1)
	with := func(edit func(*ReportOrganizationPreviewCertificateArgsV1)) ReportOrganizationPreviewCertificateArgsV1 {
		a := valid()
		edit(&a)
		return a
	}

	cases := []struct {
		name    string
		args    ReportOrganizationPreviewCertificateArgsV1
		wantErr string
	}{
		{name: "valid", args: valid()},
		{name: "empty job id", args: with(func(a *ReportOrganizationPreviewCertificateArgsV1) { a.JobID = "" }), wantErr: "job id is required"},
		{name: "empty certificate domain", args: with(func(a *ReportOrganizationPreviewCertificateArgsV1) { a.CertificateDomain = "" }), wantErr: "certificate domain is required"},
		{name: "certificate domain over limit", args: with(func(a *ReportOrganizationPreviewCertificateArgsV1) { a.CertificateDomain = nameOverLimit }), wantErr: "certificate domain is longer than 253 bytes"},
		{name: "certificate domain label over limit", args: with(func(a *ReportOrganizationPreviewCertificateArgsV1) { a.CertificateDomain = labelOverLimit }), wantErr: "a certificate domain label is longer than 63 bytes"},
		{name: "empty validation name", args: with(func(a *ReportOrganizationPreviewCertificateArgsV1) { a.ValidationName = "" }), wantErr: "validation name is required"},
		{name: "validation name over limit", args: with(func(a *ReportOrganizationPreviewCertificateArgsV1) { a.ValidationName = nameOverLimit }), wantErr: "validation name is longer than 253 bytes"},
		{name: "empty validation value", args: with(func(a *ReportOrganizationPreviewCertificateArgsV1) { a.ValidationValue = "" }), wantErr: "validation value is required"},
		{name: "validation value over limit", args: with(func(a *ReportOrganizationPreviewCertificateArgsV1) { a.ValidationValue = nameOverLimit }), wantErr: "validation value is longer than 253 bytes"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.args.Validate()
			if c.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v; want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate() = nil; want error %q", c.wantErr)
			}
			if err.Error() != c.wantErr {
				t.Fatalf("Validate() = %q; want %q", err.Error(), c.wantErr)
			}
		})
	}
}

func TestReportPreviewHostnameArgsV1Validate(t *testing.T) {
	valid := func() ReportPreviewHostnameArgsV1 {
		return ReportPreviewHostnameArgsV1{
			TaskID:             "t",
			JobID:              "j",
			PreviewID:          "p",
			Hostname:           "api-k3m9qz.x7f2q9.deploymentpreview.com",
			DistributionDomain: "d123456789abcd.cloudfront.net",
		}
	}
	nameAtLimit := domainOfBytes(MaxPreviewHostnameBytes)
	nameOverLimit := domainOfBytes(MaxPreviewHostnameBytes + 1)
	labelOverLimit := strings.Repeat("a", MaxPreviewHostnameLabelBytes+1)

	cases := []struct {
		name    string
		args    ReportPreviewHostnameArgsV1
		wantErr string
	}{
		{name: "valid", args: valid()},
		{name: "empty task id", args: func() ReportPreviewHostnameArgsV1 { a := valid(); a.TaskID = ""; return a }(), wantErr: "task id is required"},
		{name: "empty job id", args: func() ReportPreviewHostnameArgsV1 { a := valid(); a.JobID = ""; return a }(), wantErr: "job id is required"},
		{name: "empty preview id", args: func() ReportPreviewHostnameArgsV1 { a := valid(); a.PreviewID = ""; return a }(), wantErr: "preview id is required"},
		{name: "empty hostname", args: func() ReportPreviewHostnameArgsV1 { a := valid(); a.Hostname = ""; return a }(), wantErr: "hostname is required"},
		{name: "hostname at limit", args: func() ReportPreviewHostnameArgsV1 { a := valid(); a.Hostname = nameAtLimit; return a }()},
		{name: "hostname with trailing dot at limit", args: func() ReportPreviewHostnameArgsV1 { a := valid(); a.Hostname = nameAtLimit + "."; return a }()},
		{name: "hostname over limit", args: func() ReportPreviewHostnameArgsV1 { a := valid(); a.Hostname = nameOverLimit; return a }(), wantErr: "hostname is longer than 253 bytes"},
		{name: "hostname label over limit", args: func() ReportPreviewHostnameArgsV1 { a := valid(); a.Hostname = labelOverLimit; return a }(), wantErr: "a hostname label is longer than 63 bytes"},
		{name: "empty distribution domain", args: func() ReportPreviewHostnameArgsV1 { a := valid(); a.DistributionDomain = ""; return a }(), wantErr: "distribution domain is required"},
		{name: "distribution domain at limit", args: func() ReportPreviewHostnameArgsV1 { a := valid(); a.DistributionDomain = nameAtLimit; return a }()},
		{name: "distribution domain over limit", args: func() ReportPreviewHostnameArgsV1 { a := valid(); a.DistributionDomain = nameOverLimit; return a }(), wantErr: "distribution domain is longer than 253 bytes"},
		{name: "distribution domain label over limit", args: func() ReportPreviewHostnameArgsV1 { a := valid(); a.DistributionDomain = labelOverLimit; return a }(), wantErr: "a distribution domain label is longer than 63 bytes"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.args.Validate()
			if c.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v; want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate() = nil; want error %q", c.wantErr)
			}
			if err.Error() != c.wantErr {
				t.Fatalf("Validate() = %q; want %q", err.Error(), c.wantErr)
			}
		})
	}
}
