package tasks

import "github.com/deployment-io/deployment-runner-kit/types"

// OpenTaskPreviewBranchV1 is one Task repository's own Task branch for an
// Open preview Job. Index is the 0-based index into the Job's Repositories;
// BranchName is that repository's own Task branch, "" when the Task has none
// for it.
type OpenTaskPreviewBranchV1 struct {
	Index      int    `json:"index"`
	BranchName string `json:"branchName"`
}

// Open preview states. Persisted: never change these strings.
const (
	// TaskPreviewOpenStateQueued is set by app-server when it claims the Open
	// preview Job.
	TaskPreviewOpenStateQueued  = "queued"
	TaskPreviewOpenStateRunning = "running"
	// TaskPreviewOpenStateDone: every preview deploy finished, each with its
	// own OK.
	TaskPreviewOpenStateDone = "done"
	// TaskPreviewOpenStateFailed: the Job couldn't redeploy; Reason says why.
	TaskPreviewOpenStateFailed = "failed"
)

// TaskPreviewOpenResultV1 is one preview's redeploy. Kind uses the same
// values as TaskEventPreviewDeployV1.Kind.
type TaskPreviewOpenResultV1 struct {
	Repository string   `json:"repository"`
	Kind       string   `json:"kind"`
	PreviewID  string   `json:"previewID"`
	URL        string   `json:"url"`
	OK         bool     `json:"ok"`
	Error      string   `json:"error"`
	Roles      []string `json:"roles"`
}

// TaskPreviewOpenReportV1 is one report of an Open preview Job, CUMULATIVE:
// Previews are every preview finished so far.
type TaskPreviewOpenReportV1 struct {
	State    string                    `json:"state"`
	Reason   string                    `json:"reason"`
	Previews []TaskPreviewOpenResultV1 `json:"previews"`
}

// Caps applied by Bound.
const (
	MaxTaskPreviewOpenResults   = 20
	MaxTaskPreviewOpenTextBytes = 500
)

// Bound caps the report in place: it drops Previews past
// MaxTaskPreviewOpenResults and truncates every text field (the report's own
// Reason, and each result's Repository, Kind, PreviewID, URL, Error and
// Roles entries) to MaxTaskPreviewOpenTextBytes, cutting on a UTF-8
// boundary; each result's Roles list is also capped at
// MaxTaskPreviewOpenResults entries.
func (r *TaskPreviewOpenReportV1) Bound() {
	r.Reason = capBytes(r.Reason, MaxTaskPreviewOpenTextBytes)
	if len(r.Previews) > MaxTaskPreviewOpenResults {
		r.Previews = r.Previews[:MaxTaskPreviewOpenResults]
	}
	for i := range r.Previews {
		p := &r.Previews[i]
		p.Repository = capBytes(p.Repository, MaxTaskPreviewOpenTextBytes)
		p.Kind = capBytes(p.Kind, MaxTaskPreviewOpenTextBytes)
		p.PreviewID = capBytes(p.PreviewID, MaxTaskPreviewOpenTextBytes)
		p.URL = capBytes(p.URL, MaxTaskPreviewOpenTextBytes)
		p.Error = capBytes(p.Error, MaxTaskPreviewOpenTextBytes)
		if len(p.Roles) > MaxTaskPreviewOpenResults {
			p.Roles = p.Roles[:MaxTaskPreviewOpenResults]
		}
		for j := range p.Roles {
			p.Roles[j] = capBytes(p.Roles[j], MaxTaskPreviewOpenTextBytes)
		}
	}
}

// UpdateTaskPreviewOpenDtoV1 carries one report of an Open preview Job to
// deployment-server (Jobs.UpdateTaskPreviewOpenV1), which validates it,
// bounds it and stores it on the Task.
type UpdateTaskPreviewOpenDtoV1 struct {
	TaskID string
	JobID  string
	Report TaskPreviewOpenReportV1
}

type UpdateTaskPreviewOpenArgsV1 struct {
	types.AuthArgsV1
	Update UpdateTaskPreviewOpenDtoV1
}

// UpdateTaskPreviewOpenReplyV1: Stop tells the runner the Task's Open preview
// is no longer this Job's.
type UpdateTaskPreviewOpenReplyV1 struct {
	Done bool
	Stop bool
}
