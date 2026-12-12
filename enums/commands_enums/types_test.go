package commands_enums

import "testing"

func TestRunQAStage(t *testing.T) {
	if RunQAStage != 34 {
		t.Errorf("RunQAStage = %d; want 34", RunQAStage)
	}
	if got := RunQAStage.String(); got != "Run QA Stage" {
		t.Errorf("RunQAStage.String() = %q; want %q", got, "Run QA Stage")
	}
	if RunReviewStage != 33 {
		t.Errorf("RunReviewStage = %d; want 33", RunReviewStage)
	}
}

func TestRunProductionQA(t *testing.T) {
	if RunProductionQA != 35 {
		t.Errorf("RunProductionQA = %d; want 35", RunProductionQA)
	}
	if got := RunProductionQA.String(); got != "Run Production QA" {
		t.Errorf("RunProductionQA.String() = %q; want %q", got, "Run Production QA")
	}
}

func TestDeleteAwsCloudMapNamespaces(t *testing.T) {
	if DeleteAwsCloudMapNamespaces != 36 {
		t.Errorf("DeleteAwsCloudMapNamespaces = %d; want 36", DeleteAwsCloudMapNamespaces)
	}
	if got := DeleteAwsCloudMapNamespaces.String(); got != "Delete AWS Cloud Map Namespaces" {
		t.Errorf("DeleteAwsCloudMapNamespaces.String() = %q; want %q", got, "Delete AWS Cloud Map Namespaces")
	}
}

func TestRunProductionWatch(t *testing.T) {
	if RunProductionWatch != 37 {
		t.Errorf("RunProductionWatch = %d; want 37", RunProductionWatch)
	}
	if got := RunProductionWatch.String(); got != "Run Production Watch" {
		t.Errorf("RunProductionWatch.String() = %q; want %q", got, "Run Production Watch")
	}
}

func TestRunDependencyBump(t *testing.T) {
	if RunDependencyBump != 38 {
		t.Errorf("RunDependencyBump = %d; want 38", RunDependencyBump)
	}
	if got := RunDependencyBump.String(); got != "Run Dependency Bump" {
		t.Errorf("RunDependencyBump.String() = %q; want %q", got, "Run Dependency Bump")
	}
}

func TestOpenTaskPreview(t *testing.T) {
	if OpenTaskPreview != 39 {
		t.Errorf("OpenTaskPreview = %d; want 39", OpenTaskPreview)
	}
	if got := OpenTaskPreview.String(); got != "Open Task Preview" {
		t.Errorf("OpenTaskPreview.String() = %q; want %q", got, "Open Task Preview")
	}
}

// RunNewAutomation and RunNewAgent are deprecated (the automations feature is
// gone) but old job documents still store them, so their values must not move.
func TestDeprecatedAutomationCommandValues(t *testing.T) {
	if RunNewAutomation != 24 {
		t.Errorf("RunNewAutomation = %d; want 24", RunNewAutomation)
	}
	if RunNewAgent != 25 {
		t.Errorf("RunNewAgent = %d; want 25", RunNewAgent)
	}
}
