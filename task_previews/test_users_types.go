package task_previews

import (
	"fmt"

	"github.com/deployment-io/deployment-runner-kit/types"
)

// MaxPreviewTestUsers is the most test users one backend preview's seed command
// creates, matching app-server's previewRolesMax.
const MaxPreviewTestUsers = 10

// Field limits Validate enforces on each test user, in bytes. The runner
// generates 24-character passwords and qa-<role>-<8 hex>@example.com emails,
// so these only stop an oversized value reaching deployment-server's storage.
// A role's format is checked by kit; the 32 bytes match app-server's role
// rule (at most 32 characters, all ASCII).
const (
	MaxPreviewTestUserRoleBytes     = 32
	MaxPreviewTestUserEmailBytes    = 254
	MaxPreviewTestUserPasswordBytes = 128
)

// PreviewTestUserV1 is one test user a backend preview's seed command created.
// Password is a secret: never in a log, event, tool result or error message —
// String and GoString print only Role and Email, so %v, %+v and %#v of a user,
// a slice of users or SaveTestUsersArgsV1 never leak it, and json:"-" keeps it
// out of encoding/json and JSON-based loggers. The RPC travels over gob, which
// ignores JSON tags, so the password still reaches deployment-server.
type PreviewTestUserV1 struct {
	Role     string
	Email    string
	Password string `json:"-"`
}

func (u PreviewTestUserV1) String() string {
	return fmt.Sprintf("role=%s email=%s", u.Role, u.Email)
}

func (u PreviewTestUserV1) GoString() string {
	return u.String()
}

// SaveTestUsersArgsV1 is sent to deployment-server's RPC
// TaskPreviews.SaveTestUsersV1 after every backend preview deploy.
//
// JobID is the hex ID of the Job that deployed the preview; deployment-server
// accepts a save only when that Job exists in the organization, its type is
// RunTaskStep or RebuildTaskPreview, its state is Running and its TaskID equals
// TaskID. PreviewID is the backend preview's Deployment ID
// (EnsureTaskPreviewReplyV1.PreviewID), the same ID the test-user email ends
// with.
//
// Users (0 to MaxPreviewTestUsers) replace every user stored for that
// PreviewID; an empty Users, sent when the seed command failed or didn't run,
// clears them.
type SaveTestUsersArgsV1 struct {
	types.AuthArgsV1
	TaskID    string
	JobID     string
	PreviewID string
	Users     []PreviewTestUserV1
}

// Validate reports why a SaveTestUsersArgsV1 can't be accepted. Error texts
// are fixed and never contain a password (they may name a role, only after its
// length is checked). Role format is checked by kit, not here; field lengths
// are capped here (MaxPreviewTestUserRoleBytes, MaxPreviewTestUserEmailBytes,
// MaxPreviewTestUserPasswordBytes).
func (a SaveTestUsersArgsV1) Validate() error {
	if a.TaskID == "" {
		return fmt.Errorf("task id is required")
	}
	if a.JobID == "" {
		return fmt.Errorf("job id is required")
	}
	if a.PreviewID == "" {
		return fmt.Errorf("preview id is required")
	}
	if len(a.Users) > MaxPreviewTestUsers {
		return fmt.Errorf("at most %d test users are allowed", MaxPreviewTestUsers)
	}
	seenRoles := make(map[string]bool, len(a.Users))
	for _, u := range a.Users {
		if u.Role == "" {
			return fmt.Errorf("a test user's role is required")
		}
		if len(u.Role) > MaxPreviewTestUserRoleBytes {
			return fmt.Errorf("a test user's role is longer than %d bytes", MaxPreviewTestUserRoleBytes)
		}
		if u.Email == "" {
			return fmt.Errorf("test user %q: email is required", u.Role)
		}
		if len(u.Email) > MaxPreviewTestUserEmailBytes {
			return fmt.Errorf("test user %q: email is longer than %d bytes", u.Role, MaxPreviewTestUserEmailBytes)
		}
		if u.Password == "" {
			return fmt.Errorf("test user %q: password is required", u.Role)
		}
		if len(u.Password) > MaxPreviewTestUserPasswordBytes {
			return fmt.Errorf("test user %q: password is longer than %d bytes", u.Role, MaxPreviewTestUserPasswordBytes)
		}
		if seenRoles[u.Role] {
			return fmt.Errorf("role %q is repeated", u.Role)
		}
		seenRoles[u.Role] = true
	}
	return nil
}

// SaveTestUsersReplyV1: Stored is how many users were stored for PreviewID
// (0 when Users cleared them).
type SaveTestUsersReplyV1 struct {
	Stored int
}
