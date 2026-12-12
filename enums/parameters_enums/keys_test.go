package parameters_enums

import (
	"strconv"
	"testing"
)

// Job parameters are PERSISTED as a map keyed by these strings —
// job.Parameters is a map[string]interface{} in Mongo, and the runner reads
// values back out by the same key. Changing one orphans that parameter on every
// existing job: the value survives under the old key and is simply never read,
// so the job runs with the field silently absent.
//
// This package had no tests at all, while carrying the most exposed strings in
// the catalogue work.
//
// The contract is that a key's string IS its decimal value, which makes this
// exhaustive BY CONSTRUCTION — it walks keyMap, so a key added tomorrow is
// covered without anyone remembering to list it. That is deliberately stronger
// than the hand-maintained pinning the model and provider tests use, where no
// such relationship exists to lean on.
func TestKeyStringsAreTheEnumValue(t *testing.T) {
	if len(keyMap) == 0 {
		t.Fatal("keyMap is empty; this test would pass vacuously")
	}
	for k, want := range keyMap {
		if got := strconv.Itoa(int(k)); got != want {
			t.Errorf("%s: keyMap says %q but the enum value is %s — the persisted key must be the value, or a typo silently orphans the parameter",
				k.String(), want, got)
		}
		got, err := k.Key()
		if err != nil || got != want {
			t.Errorf("%s.Key() = %q, %v; want %q", k.String(), got, err, want)
		}
	}
}

// Two keys sharing a string would make one overwrite the other on every job —
// last writer wins, and the loser reads back the wrong value rather than
// nothing.
func TestKeyStringsAreUnique(t *testing.T) {
	seen := map[string]Key{}
	for k, s := range keyMap {
		if prev, dup := seen[s]; dup {
			t.Errorf("key %q is shared by %s and %s; one would overwrite the other in job.Parameters", s, prev.String(), k.String())
		}
		seen[s] = k
	}
}

// An unmapped key must ERROR rather than return "", which would write every
// such parameter under the empty string and collide them all together.
func TestUnmappedKeyErrors(t *testing.T) {
	if _, err := Key(99999).Key(); err == nil {
		t.Error("an unmapped key must error, not return an empty key")
	}
}

func TestRestartOnlyKey(t *testing.T) {
	if RestartOnly != 130 {
		t.Errorf("RestartOnly = %d; want 130", RestartOnly)
	}
	if got := RestartOnly.String(); got != "restart only" {
		t.Errorf("RestartOnly.String() = %q; want %q", got, "restart only")
	}
	if got, err := RestartOnly.Key(); err != nil || got != "130" {
		t.Errorf("RestartOnly.Key() = %q, %v; want %q", got, err, "130")
	}
}

func TestReviewShadowEffortKey(t *testing.T) {
	if ReviewShadowEffort != 131 {
		t.Errorf("ReviewShadowEffort = %d; want 131", ReviewShadowEffort)
	}
	if got := ReviewShadowEffort.String(); got != "review shadow effort" {
		t.Errorf("ReviewShadowEffort.String() = %q; want %q", got, "review shadow effort")
	}
	if got, err := ReviewShadowEffort.Key(); err != nil || got != "131" {
		t.Errorf("ReviewShadowEffort.Key() = %q, %v; want %q", got, err, "131")
	}
}

func TestContextRefreshKeys(t *testing.T) {
	cases := []struct {
		key    Key
		value  Key
		str    string
		decStr string
	}{
		{RefreshInfraContext, 132, "refresh infra context", "132"},
		{RefreshRepoCatalog, 133, "refresh repo catalog", "133"},
		{ReviewLevel, 134, "review level", "134"},
		{QAModel, 135, "qa model", "135"},
		{QAAgentType, 136, "qa agent type", "136"},
		{QAAgentEnvVars, 137, "qa agent env vars", "137"},
		{QAAgentProvider, 138, "qa agent provider", "138"},
		{VerifyBrowserImage, 139, "verify browser image", "139"},
		{ProductionQATargets, 140, "production qa targets", "140"},
		{PreDeployCommand, 141, "pre deploy command", "141"},
		{TaskSecurityGroupIds, 142, "task security group ids", "142"},
		{CloudMapNamespaceNames, 144, "cloud map namespace names", "144"},
		{ProductionWatchTargets, 145, "production watch targets", "145"},
		{ProductionEvidence, 146, "production evidence", "146"},
		{DependencyBumpRequest, 147, "dependency bump request", "147"},
		{StartUpBumpSources, 148, "start up bump sources", "148"},
		{RebuildTaskPreviewBranches, 149, "rebuild task preview branches", "149"},
	}
	for _, c := range cases {
		if c.key != c.value {
			t.Errorf("key = %d; want %d", c.key, c.value)
		}
		if got := c.key.String(); got != c.str {
			t.Errorf("%d.String() = %q; want %q", c.value, got, c.str)
		}
		if got, err := c.key.Key(); err != nil || got != c.decStr {
			t.Errorf("%d.Key() = %q, %v; want %q", c.value, got, err, c.decStr)
		}
	}
}

// Keys 83–95 belonged to the removed automations feature and stored job
// documents may still contain them. A key reusing one of those numbers would
// read a stale automation value back as its own, so they stay retired.
func TestRetiredAutomationKeysAreNotReused(t *testing.T) {
	retired := map[string]bool{}
	for n := 83; n <= 95; n++ {
		retired[strconv.Itoa(n)] = true
	}
	for k, s := range keyMap {
		if k >= 83 && k <= 95 {
			t.Errorf("%s = %d reuses a retired automations key number (83–95)", k.String(), k)
		}
		if retired[s] {
			t.Errorf("%s maps to %q, a retired automations key (83–95)", k.String(), s)
		}
	}
}
