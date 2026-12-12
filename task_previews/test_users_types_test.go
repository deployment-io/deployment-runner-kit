package task_previews

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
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
			name: "fields at their limits",
			args: SaveTestUsersArgsV1{TaskID: "t", JobID: "j", PreviewID: "p", Users: []PreviewTestUserV1{{
				Role:     strings.Repeat("r", MaxPreviewTestUserRoleBytes),
				Email:    strings.Repeat("e", MaxPreviewTestUserEmailBytes-len("@example.com")) + "@example.com",
				Password: strings.Repeat("p", MaxPreviewTestUserPasswordBytes),
			}}},
		},
		{
			name:    "role over the limit",
			args:    SaveTestUsersArgsV1{TaskID: "t", JobID: "j", PreviewID: "p", Users: []PreviewTestUserV1{{Role: strings.Repeat("r", MaxPreviewTestUserRoleBytes+1), Email: "e@example.com", Password: secretPassword}}},
			wantErr: true,
		},
		{
			name:    "email over the limit",
			args:    SaveTestUsersArgsV1{TaskID: "t", JobID: "j", PreviewID: "p", Users: []PreviewTestUserV1{{Role: "owner", Email: strings.Repeat("e", MaxPreviewTestUserEmailBytes-len("@example.com")+1) + "@example.com", Password: secretPassword}}},
			wantErr: true,
		},
		{
			name:    "password over the limit",
			args:    SaveTestUsersArgsV1{TaskID: "t", JobID: "j", PreviewID: "p", Users: []PreviewTestUserV1{{Role: "owner", Email: "e@example.com", Password: secretPassword + strings.Repeat("p", MaxPreviewTestUserPasswordBytes)}}},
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

// encoding/json (and loggers built on it) must never emit the password, of a
// user, a slice of users or the args; role and email still encode.
func TestPreviewTestUsersNeverEncodePasswordToJSON(t *testing.T) {
	u := PreviewTestUserV1{Role: "owner", Email: "qa-owner-1a2b3c4d@example.com", Password: secretPassword}
	args := SaveTestUsersArgsV1{TaskID: "t1", JobID: "j1", PreviewID: "p1", Users: []PreviewTestUserV1{u}}
	for label, v := range map[string]interface{}{
		"user":  u,
		"slice": []PreviewTestUserV1{u},
		"args":  args,
		"ptr":   &args,
	} {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("%s: json.Marshal: %v", label, err)
		}
		noneContainPassword(t, label+" json", string(b))
		if !strings.Contains(string(b), u.Email) || !strings.Contains(string(b), u.Role) {
			t.Errorf("%s json = %s; want role and email", label, b)
		}
	}
}

// The RPC travels over gob, which ignores json:"-": the password must still
// reach deployment-server.
func TestSaveTestUsersArgsV1GobKeepsPassword(t *testing.T) {
	in := SaveTestUsersArgsV1{TaskID: "t1", JobID: "j1", PreviewID: "p1", Users: []PreviewTestUserV1{{Role: "owner", Email: "e@example.com", Password: secretPassword}}}
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(in); err != nil {
		t.Fatalf("gob encode: %v", err)
	}
	var out SaveTestUsersArgsV1
	if err := gob.NewDecoder(&buf).Decode(&out); err != nil {
		t.Fatalf("gob decode: %v", err)
	}
	if len(out.Users) != 1 || out.Users[0].Password != secretPassword {
		t.Errorf("gob round trip lost the password")
	}
}
