package task_previews

import (
	"regexp"
	"strings"
)

var apiPathPrefixSegmentPattern = regexp.MustCompile(`^[A-Za-z0-9._~-]{1,40}$`)

// ValidAPIPathPrefix reports whether p is a well-formed PreviewAPIPathPrefix:
// it starts with "/", does not end with "/", and has 1 to 5 segments, each
// 1-40 characters of letters, digits and . _ ~ -, none being "." or "..".
func ValidAPIPathPrefix(p string) bool {
	if p == "" || p[0] != '/' || strings.HasSuffix(p, "/") {
		return false
	}
	segments := strings.Split(p[1:], "/")
	if len(segments) > 5 {
		return false
	}
	for _, s := range segments {
		if s == "." || s == ".." || !apiPathPrefixSegmentPattern.MatchString(s) {
			return false
		}
	}
	return true
}
