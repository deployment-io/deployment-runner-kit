package task_previews

import (
	"fmt"
	"strings"
	"testing"
)

const secretPassword = "super-secret-password-xyz"

func noneContainPassword(t *testing.T, label, s string) {
	t.Helper()
	if strings.Contains(s, secretPassword) {
		t.Errorf("%s leaked the password: %s", label, s)
	}
}

func TestPreviewTestUserV1NeverPrintsPassword(t *testing.T) {
	u := PreviewTestUserV1{Role: "owner", Email: "qa-owner-1a2b3c4d@example.com", Password: secretPassword}

	for label, s := range map[string]string{
		"%v":  fmt.Sprintf("%v", u),
		"%+v": fmt.Sprintf("%+v", u),
		"%#v": fmt.Sprintf("%#v", u),
	} {
		noneContainPassword(t, label, s)
		if !strings.Contains(s, u.Role) || !strings.Contains(s, u.Email) {
			t.Errorf("%s = %q; want it to contain role and email", label, s)
		}
	}
}

func TestPreviewTestUserV1SliceNeverPrintsPassword(t *testing.T) {
	users := []PreviewTestUserV1{
		{Role: "owner", Email: "qa-owner-1a2b3c4d@example.com", Password: secretPassword},
		{Role: "member", Email: "qa-member-1a2b3c4d@example.com", Password: secretPassword + "-2"},
	}

	for label, s := range map[string]string{
		"%v":  fmt.Sprintf("%v", users),
		"%+v": fmt.Sprintf("%+v", users),
		"%#v": fmt.Sprintf("%#v", users),
	} {
		noneContainPassword(t, label, s)
	}
}

func TestSaveTestUsersArgsV1NeverPrintsPassword(t *testing.T) {
	args := SaveTestUsersArgsV1{
		TaskID:    "t1",
		JobID:     "j1",
		PreviewID: "p1",
		Users: []PreviewTestUserV1{
			{Role: "owner", Email: "qa-owner-1a2b3c4d@example.com", Password: secretPassword},
		},
	}

	for label, s := range map[string]string{
		"%v":  fmt.Sprintf("%v", args),
		"%+v": fmt.Sprintf("%+v", args),
		"%#v": fmt.Sprintf("%#v", args),
	} {
		noneContainPassword(t, label, s)
	}
}

func TestSaveTestUsersArgsV1Validate(t *testing.T) {
	validUser := func(role string) PreviewTestUserV1 {
		return PreviewTestUserV1{Role: role, Email: "qa-" + role + "@example.com", Password: "pw"}
	}
	tenUsers := make([]PreviewTestUserV1, 0, MaxPreviewTestUsers)
	for i := 0; i < MaxPreviewTestUsers; i++ {
		tenUsers = append(tenUsers, validUser(fmt.Sprintf("role%d", i)))
	}
	elevenUsers := append(append([]PreviewTestUserV1{}, tenUsers...), validUser("one-too-many"))

	cases := []struct {
		name    string
		args    SaveTestUsersArgsV1
		wantErr bool
	}{
		{
			name: "valid with zero users",
			args: SaveTestUsersArgsV1{TaskID: "t", JobID: "j", PreviewID: "p"},
		},
		{
			name: "valid with max users",
			args: SaveTestUsersArgsV1{TaskID: "t", JobID: "j", PreviewID: "p", Users: tenUsers},
		},
		{
			name:    "empty task id",
			args:    SaveTestUsersArgsV1{JobID: "j", PreviewID: "p"},
			wantErr: true,
		},
		{
			name:    "empty job id",
			args:    SaveTestUsersArgsV1{TaskID: "t", PreviewID: "p"},
			wantErr: true,
		},
		{
			name:    "empty preview id",
			args:    SaveTestUsersArgsV1{TaskID: "t", JobID: "j"},
			wantErr: true,
		},
		{
			name:    "eleven users",
			args:    SaveTestUsersArgsV1{TaskID: "t", JobID: "j", PreviewID: "p", Users: elevenUsers},
			wantErr: true,
		},
		{
			name:    "empty role",
			args:    SaveTestUsersArgsV1{TaskID: "t", JobID: "j", PreviewID: "p", Users: []PreviewTestUserV1{{Role: "", Email: "e@example.com", Password: secretPassword}}},
			wantErr: true,
		},
		{
			name:    "empty email",
			args:    SaveTestUsersArgsV1{TaskID: "t", JobID: "j", PreviewID: "p", Users: []PreviewTestUserV1{{Role: "owner", Email: "", Password: secretPassword}}},
			wantErr: true,
		},
		{
			name:    "empty password",
			args:    SaveTestUsersArgsV1{TaskID: "t", JobID: "j", PreviewID: "p", Users: []PreviewTestUserV1{{Role: "owner", Email: "e@example.com", Password: ""}}},
			wantErr: true,
		},
		{
			name: "repeated role",
			args: SaveTestUsersArgsV1{TaskID: "t", JobID: "j", PreviewID: "p", Users: []PreviewTestUserV1{
				{Role: "owner", Email: "a@example.com", Password: secretPassword},
				{Role: "owner", Email: "b@example.com", Password: secretPassword + "-2"},
			}},
			wantErr: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.args.Validate()
			if c.wantErr && err == nil {
				t.Fatalf("Validate() = nil; want an error")
			}
			if !c.wantErr && err != nil {
				t.Fatalf("Validate() = %v; want nil", err)
			}
			if err != nil {
				noneContainPassword(t, "error text", err.Error())
				if strings.Contains(err.Error(), secretPassword) {
					t.Errorf("error text contains the password: %s", err.Error())
				}
			}
		})
	}
}
