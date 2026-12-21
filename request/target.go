package request

import (
	"net/url"
	"path"
	"strings"
)

// ParseCanonicalTarget parses an HTTP request target without normalizing its
// path. It rejects targets that a server mux could redirect or reinterpret.
func ParseCanonicalTarget(value string) (*url.URL, bool) {
	if value == "" || value != strings.TrimSpace(value) {
		return nil, false
	}
	target, err := url.ParseRequestURI(value)
	if err != nil || target.IsAbs() || target.Host != "" || target.Fragment != "" ||
		target.Path == "" || !strings.HasPrefix(target.Path, "/") || target.RawPath != "" ||
		target.EscapedPath() != target.Path || path.Clean(target.Path) != target.Path {
		return nil, false
	}
	return target, true
}
