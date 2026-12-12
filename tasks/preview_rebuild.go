package tasks

// RebuildTaskPreviewBranchV1 is one Task repository's own Task branch for a
// Rebuild preview Job. Index is the 0-based index into the Job's Repositories;
// BranchName is that repository's own Task branch, "" when the Task has none
// for it.
//
// A Rebuild preview Job reports no progress of its own: its Job state and
// error say whether it is queued, running, done or failed, and each preview
// it redeploys sends the usual preview_deploy_finished Task event.
type RebuildTaskPreviewBranchV1 struct {
	Index      int    `json:"index"`
	BranchName string `json:"branchName"`
}
