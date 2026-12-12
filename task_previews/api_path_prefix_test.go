package task_previews

import "testing"

func TestValidAPIPathPrefix(t *testing.T) {
	cases := map[string]bool{
		"/v1":          true,
		"/api/v2":      true,
		"":             false,
		"/":            false,
		"/v1/":         false,
		"v1":           false,
		"/v1?x=1":      false,
		"/v1#a":        false,
		"//v1":         false,
		"/a/b/c/d/e/f": false,
		"/..":          false,
		"/v 1":         false,
	}
	for p, want := range cases {
		if got := ValidAPIPathPrefix(p); got != want {
			t.Errorf("ValidAPIPathPrefix(%q) = %v; want %v", p, got, want)
		}
	}
}
