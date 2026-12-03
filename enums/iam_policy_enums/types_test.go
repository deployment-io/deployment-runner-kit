package iam_policy_enums

import (
	"slices"
	"testing"
)

// The controller resizes the runner machine with UpdateStack on its own
// stack. CloudFormation performs that update with the controller's
// permissions, including resolving the launch template's Fn::GetAtt on the
// instance profile, so every action the update needs must be in the bundle.
func TestControllerStartGrantsStackUpdateActions(t *testing.T) {
	actions, err := Type(AwsDeploymentRunnerControllerStart).GetPolicyDataActions()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"cloudformation:DescribeStacks",
		"cloudformation:DescribeStackResources",
		"cloudformation:DescribeStackEvents",
		"cloudformation:UpdateStack",
		"ssm:GetParameters",
		"iam:GetInstanceProfile",
	} {
		if !slices.Contains(actions, want) {
			t.Errorf("AwsDeploymentRunnerControllerStart lacks %s", want)
		}
	}
}
