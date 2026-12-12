package tasks

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestOpenTaskPreviewBranchJSON(t *testing.T) {
	in := OpenTaskPreviewBranchV1{Index: 1, BranchName: "task-123"}
	data, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]interface{}
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"index", "branchName"} {
		if _, ok := fields[k]; !ok {
			t.Errorf("missing JSON field %q in %s", k, data)
		}
	}
	var out OpenTaskPreviewBranchV1
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if out != in {
		t.Errorf("round trip: got %+v, want %+v", out, in)
	}
}

func TestTaskPreviewOpenStates(t *testing.T) {
	cases := map[string]string{
		TaskPreviewOpenStateQueued:  "queued",
		TaskPreviewOpenStateRunning: "running",
		TaskPreviewOpenStateDone:    "done",
		TaskPreviewOpenStateFailed:  "failed",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("state = %q; want %q", got, want)
		}
	}
}

func TestTaskPreviewOpenReportBound(t *testing.T) {
	long := strings.Repeat("a", MaxTaskPreviewOpenTextBytes+100)
	longRoles := make([]string, 0, MaxTaskPreviewOpenResults+5)
	for i := 0; i < MaxTaskPreviewOpenResults+5; i++ {
		longRoles = append(longRoles, long)
	}
	previews := make([]TaskPreviewOpenResultV1, 0, MaxTaskPreviewOpenResults+5)
	for i := 0; i < MaxTaskPreviewOpenResults+5; i++ {
		previews = append(previews, TaskPreviewOpenResultV1{
			Repository: long,
			Kind:       long,
			PreviewID:  long,
			URL:        long,
			Error:      long,
			Roles:      longRoles,
		})
	}
	report := TaskPreviewOpenReportV1{State: TaskPreviewOpenStateFailed, Reason: long, Previews: previews}
	report.Bound()

	if len(report.Previews) != MaxTaskPreviewOpenResults {
		t.Errorf("len(Previews) = %d; want %d", len(report.Previews), MaxTaskPreviewOpenResults)
	}
	if len(report.Reason) > MaxTaskPreviewOpenTextBytes {
		t.Errorf("len(Reason) = %d; want <= %d", len(report.Reason), MaxTaskPreviewOpenTextBytes)
	}
	for _, p := range report.Previews {
		if len(p.Repository) > MaxTaskPreviewOpenTextBytes {
			t.Errorf("len(Repository) = %d; want <= %d", len(p.Repository), MaxTaskPreviewOpenTextBytes)
		}
		if len(p.Kind) > MaxTaskPreviewOpenTextBytes {
			t.Errorf("len(Kind) = %d; want <= %d", len(p.Kind), MaxTaskPreviewOpenTextBytes)
		}
		if len(p.PreviewID) > MaxTaskPreviewOpenTextBytes {
			t.Errorf("len(PreviewID) = %d; want <= %d", len(p.PreviewID), MaxTaskPreviewOpenTextBytes)
		}
		if len(p.URL) > MaxTaskPreviewOpenTextBytes {
			t.Errorf("len(URL) = %d; want <= %d", len(p.URL), MaxTaskPreviewOpenTextBytes)
		}
		if len(p.Error) > MaxTaskPreviewOpenTextBytes {
			t.Errorf("len(Error) = %d; want <= %d", len(p.Error), MaxTaskPreviewOpenTextBytes)
		}
		if len(p.Roles) != MaxTaskPreviewOpenResults {
			t.Errorf("len(Roles) = %d; want %d", len(p.Roles), MaxTaskPreviewOpenResults)
		}
		for _, role := range p.Roles {
			if len(role) > MaxTaskPreviewOpenTextBytes {
				t.Errorf("len(role) = %d; want <= %d", len(role), MaxTaskPreviewOpenTextBytes)
			}
		}
	}

	// A multi-byte rune right at the cut point must not be split.
	multiByte := strings.Repeat("é", MaxTaskPreviewOpenTextBytes) // 2 bytes each
	report2 := TaskPreviewOpenReportV1{Reason: multiByte}
	report2.Bound()
	if !utf8.ValidString(report2.Reason) {
		t.Errorf("Reason was split mid-rune: %q", report2.Reason)
	}
	if len(report2.Reason) > MaxTaskPreviewOpenTextBytes {
		t.Errorf("len(Reason) = %d; want <= %d", len(report2.Reason), MaxTaskPreviewOpenTextBytes)
	}
}

func TestUpdateTaskPreviewOpenDtosGobRoundTrip(t *testing.T) {
	in := UpdateTaskPreviewOpenArgsV1{
		Update: UpdateTaskPreviewOpenDtoV1{
			TaskID: "t",
			JobID:  "j",
			Report: TaskPreviewOpenReportV1{
				State: TaskPreviewOpenStateDone,
				Previews: []TaskPreviewOpenResultV1{
					{Repository: "0-a/b", Kind: TaskEventPreviewKindBackend, PreviewID: "p1", URL: "https://a", OK: true, Roles: []string{"owner"}},
				},
			},
		},
	}
	var out UpdateTaskPreviewOpenArgsV1
	gobRoundTrip(t, in, &out)
	if out.Update.TaskID != in.Update.TaskID || out.Update.JobID != in.Update.JobID {
		t.Errorf("round trip: got %+v, want %+v", out, in)
	}
	if len(out.Update.Report.Previews) != 1 || out.Update.Report.Previews[0].PreviewID != "p1" {
		t.Errorf("previews round trip: got %+v", out.Update.Report.Previews)
	}

	var reply UpdateTaskPreviewOpenReplyV1
	gobRoundTrip(t, UpdateTaskPreviewOpenReplyV1{Done: true, Stop: true}, &reply)
	if !reply.Done || !reply.Stop {
		t.Errorf("reply round trip: %+v", reply)
	}
}
