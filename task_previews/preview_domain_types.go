package task_previews

import (
	"fmt"
	"strings"

	"github.com/deployment-io/deployment-runner-kit/types"
)

// Byte limits Validate enforces on domain-name-shaped fields below (RFC 1035).
// A name's length excludes one trailing dot, and the labels checked against
// MaxPreviewHostnameLabelBytes are the parts between dots (an empty last part
// after a trailing dot is allowed). Format — which domain, which characters —
// is checked by kit, not here.
const (
	MaxPreviewHostnameBytes      = 253
	MaxPreviewHostnameLabelBytes = 63
)

// nameAndLabelsOverLimit reports whether name (stripped of one trailing dot)
// is longer than MaxPreviewHostnameBytes, or any of its dot-separated labels
// is longer than MaxPreviewHostnameLabelBytes.
func nameAndLabelsOverLimit(name string) (nameOverLimit, labelOverLimit bool) {
	trimmed := strings.TrimSuffix(name, ".")
	if len(trimmed) > MaxPreviewHostnameBytes {
		nameOverLimit = true
	}
	for _, label := range strings.Split(trimmed, ".") {
		if len(label) > MaxPreviewHostnameLabelBytes {
			labelOverLimit = true
			break
		}
	}
	return nameOverLimit, labelOverLimit
}

// ReportPreviewCertificateArgsV1 is sent to deployment-server's RPC
// TaskPreviews.ReportPreviewCertificateV1, which writes the certificate's ACM
// DNS validation record (CertificateDomain -> ValidationName/ValidationValue)
// so deployment-server can create the Route 53 record proving domain control.
//
// JobID is the hex ID of the Running RunTaskStep or RebuildTaskPreview Job of
// TaskID that sends the report (the same rule as SaveTestUsersArgsV1).
type ReportPreviewCertificateArgsV1 struct {
	types.AuthArgsV1
	TaskID string
	JobID  string

	CertificateDomain string
	ValidationName    string
	ValidationValue   string
}

// Validate reports why a ReportPreviewCertificateArgsV1 can't be accepted.
// Fields are checked in struct order; the first failure is returned. Format —
// which domain, which characters — is checked by kit, not here.
func (a ReportPreviewCertificateArgsV1) Validate() error {
	if a.TaskID == "" {
		return fmt.Errorf("task id is required")
	}
	return validatePreviewCertificateReport(a.JobID, a.CertificateDomain, a.ValidationName, a.ValidationValue)
}

// validatePreviewCertificateReport checks the fields a preview certificate
// report carries besides its Task, in this order, and returns the first
// failure. Both ReportPreviewCertificateArgsV1 and
// ReportOrganizationPreviewCertificateArgsV1 use it.
func validatePreviewCertificateReport(jobID, certificateDomain, validationName, validationValue string) error {
	if jobID == "" {
		return fmt.Errorf("job id is required")
	}
	if certificateDomain == "" {
		return fmt.Errorf("certificate domain is required")
	}
	if nameOverLimit, labelOverLimit := nameAndLabelsOverLimit(certificateDomain); nameOverLimit {
		return fmt.Errorf("certificate domain is longer than %d bytes", MaxPreviewHostnameBytes)
	} else if labelOverLimit {
		return fmt.Errorf("a certificate domain label is longer than %d bytes", MaxPreviewHostnameLabelBytes)
	}
	if validationName == "" {
		return fmt.Errorf("validation name is required")
	}
	if nameOverLimit, labelOverLimit := nameAndLabelsOverLimit(validationName); nameOverLimit {
		return fmt.Errorf("validation name is longer than %d bytes", MaxPreviewHostnameBytes)
	} else if labelOverLimit {
		return fmt.Errorf("a validation name label is longer than %d bytes", MaxPreviewHostnameLabelBytes)
	}
	if validationValue == "" {
		return fmt.Errorf("validation value is required")
	}
	if nameOverLimit, labelOverLimit := nameAndLabelsOverLimit(validationValue); nameOverLimit {
		return fmt.Errorf("validation value is longer than %d bytes", MaxPreviewHostnameBytes)
	} else if labelOverLimit {
		return fmt.Errorf("a validation value label is longer than %d bytes", MaxPreviewHostnameLabelBytes)
	}
	return nil
}

// ReportPreviewCertificateReplyV1: Written is true when deployment-server
// wrote the validation record.
type ReportPreviewCertificateReplyV1 struct {
	Written bool
}

// ReportOrganizationPreviewCertificateArgsV1 is sent to deployment-server's
// RPC TaskPreviews.ReportOrganizationPreviewCertificateV1, which writes the
// organization's preview certificate's ACM DNS validation record
// (CertificateDomain -> ValidationName/ValidationValue), as
// ReportPreviewCertificateArgsV1 does, outside any Task.
//
// JobID is the hex ID of the Running Ensure preview certificate Job
// (commands_enums.EnsurePreviewCertificate) that sends the report.
type ReportOrganizationPreviewCertificateArgsV1 struct {
	types.AuthArgsV1
	JobID string

	CertificateDomain string
	ValidationName    string
	ValidationValue   string
}

// Validate reports why a ReportOrganizationPreviewCertificateArgsV1 can't be
// accepted. Fields are checked in struct order; the first failure is
// returned. The checks and messages are ReportPreviewCertificateArgsV1's,
// minus its TaskID check.
func (a ReportOrganizationPreviewCertificateArgsV1) Validate() error {
	return validatePreviewCertificateReport(a.JobID, a.CertificateDomain, a.ValidationName, a.ValidationValue)
}

// ReportOrganizationPreviewCertificateReplyV1: Written is true when
// deployment-server wrote the validation record.
type ReportOrganizationPreviewCertificateReplyV1 struct {
	Written bool
}

// ReportPreviewHostnameArgsV1 is sent to deployment-server's RPC
// TaskPreviews.ReportPreviewHostnameV1, which writes the Route 53 alias record
// for Hostname once DistributionDomain's CloudFront distribution carries it.
//
// JobID is the hex ID of the Running RunTaskStep or RebuildTaskPreview Job of
// TaskID that sends the report (the same rule as SaveTestUsersArgsV1).
// PreviewID is EnsureTaskPreviewReplyV1.PreviewID. DistributionDomain is the
// CloudFront domain (e.g. dxxxx.cloudfront.net).
//
// The runner never reports a removal: removal runs in a DeleteDeploymentAWS
// Job, which is not a Task Job, and the servers delete records themselves.
type ReportPreviewHostnameArgsV1 struct {
	types.AuthArgsV1
	TaskID    string
	JobID     string
	PreviewID string

	Hostname           string
	DistributionDomain string
}

// Validate reports why a ReportPreviewHostnameArgsV1 can't be accepted.
// Fields are checked in struct order; the first failure is returned. Format —
// which domain, which characters — is checked by kit, not here.
func (a ReportPreviewHostnameArgsV1) Validate() error {
	if a.TaskID == "" {
		return fmt.Errorf("task id is required")
	}
	if a.JobID == "" {
		return fmt.Errorf("job id is required")
	}
	if a.PreviewID == "" {
		return fmt.Errorf("preview id is required")
	}
	if a.Hostname == "" {
		return fmt.Errorf("hostname is required")
	}
	if nameOverLimit, labelOverLimit := nameAndLabelsOverLimit(a.Hostname); nameOverLimit {
		return fmt.Errorf("hostname is longer than %d bytes", MaxPreviewHostnameBytes)
	} else if labelOverLimit {
		return fmt.Errorf("a hostname label is longer than %d bytes", MaxPreviewHostnameLabelBytes)
	}
	if a.DistributionDomain == "" {
		return fmt.Errorf("distribution domain is required")
	}
	if nameOverLimit, labelOverLimit := nameAndLabelsOverLimit(a.DistributionDomain); nameOverLimit {
		return fmt.Errorf("distribution domain is longer than %d bytes", MaxPreviewHostnameBytes)
	} else if labelOverLimit {
		return fmt.Errorf("a distribution domain label is longer than %d bytes", MaxPreviewHostnameLabelBytes)
	}
	return nil
}

// ReportPreviewHostnameReplyV1: Written is true when deployment-server wrote
// the alias record.
type ReportPreviewHostnameReplyV1 struct {
	Written bool
}
