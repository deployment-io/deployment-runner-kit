package ping

import (
	"bytes"
	"encoding/gob"
	"testing"
)

func TestArgsV2ScalingReportRoundTrip(t *testing.T) {
	report := &ScalingReportV1{
		StackID:                        "arn:aws:cloudformation:us-east-1:123456789012:stack/my-stack/abc123",
		StackSupportsScaling:           true,
		StackInstanceType:              "m6a.large",
		StackUpdateFailedInstanceType:  "m6a.xlarge",
		StackUpdateError:               "Resource creation cancelled",
		MachineStartFailedInstanceType: "m6a.2xlarge",
		MachineStartErrorCode:          "InsufficientInstanceCapacity",
		MachineStartError:              "We currently do not have sufficient capacity",
	}
	in := ArgsV2{
		Send:      "ping",
		FirstPing: true,
		ScalingReport: &ScalingReportV1{
			StackID:                        report.StackID,
			StackSupportsScaling:           report.StackSupportsScaling,
			StackInstanceType:              report.StackInstanceType,
			StackUpdateFailedInstanceType:  report.StackUpdateFailedInstanceType,
			StackUpdateError:               report.StackUpdateError,
			MachineStartFailedInstanceType: report.MachineStartFailedInstanceType,
			MachineStartErrorCode:          report.MachineStartErrorCode,
			MachineStartError:              report.MachineStartError,
		},
	}

	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(in); err != nil {
		t.Fatalf("encode: %v", err)
	}

	var out ArgsV2
	if err := gob.NewDecoder(&buf).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if out.ScalingReport == nil {
		t.Fatal("expected ScalingReport to be non-nil")
	}
	if *out.ScalingReport != *report {
		t.Fatalf("got %+v, want %+v", *out.ScalingReport, *report)
	}
}

// argsV2WithoutScalingReport mirrors an older ArgsV2 shape (runner or
// pre-scaling-report controller) that has no ScalingReport field at all.
type argsV2WithoutScalingReport struct {
	Send      string
	FirstPing bool
}

func TestArgsV2WithoutScalingReportDecodesNil(t *testing.T) {
	in := argsV2WithoutScalingReport{
		Send:      "ping",
		FirstPing: true,
	}

	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(in); err != nil {
		t.Fatalf("encode: %v", err)
	}

	var out ArgsV2
	if err := gob.NewDecoder(&buf).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if out.ScalingReport != nil {
		t.Fatalf("expected ScalingReport to be nil, got %+v", out.ScalingReport)
	}
	if out.Send != "ping" || !out.FirstPing {
		t.Fatalf("got %+v, want Send=ping FirstPing=true", out)
	}
}

func TestReplyV2DesiredInstanceTypeRoundTrip(t *testing.T) {
	in := ReplyV2{
		Send:                     "pong",
		DesiredInstanceType:      "m6a.xlarge",
		DesiredInstanceTypeSetTs: 1234567890,
	}

	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(in); err != nil {
		t.Fatalf("encode: %v", err)
	}

	var out ReplyV2
	if err := gob.NewDecoder(&buf).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if out.DesiredInstanceType != in.DesiredInstanceType || out.DesiredInstanceTypeSetTs != in.DesiredInstanceTypeSetTs {
		t.Fatalf("got %+v, want %+v", out, in)
	}
}
