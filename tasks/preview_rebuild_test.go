package tasks

import (
	"encoding/json"
	"testing"
)

func TestRebuildTaskPreviewBranchJSON(t *testing.T) {
	in := RebuildTaskPreviewBranchV1{Index: 1, BranchName: "task-123"}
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
	var out RebuildTaskPreviewBranchV1
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if out != in {
		t.Errorf("round trip: got %+v, want %+v", out, in)
	}
}
