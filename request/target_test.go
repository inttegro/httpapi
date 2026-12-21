package request

import "testing"

func TestParseCanonicalTarget(t *testing.T) {
	for _, value := range []string{
		"/orders/../orders/new",
		"/orders//new",
		"/orders/%6eew",
		"/orders/%2e%2e/orders/new",
		"/orders/new/",
		"https://upper.example/orders/new",
		" /orders/new",
	} {
		if target, ok := ParseCanonicalTarget(value); ok {
			t.Fatalf("target %q accepted as %#v", value, target)
		}
	}

	for _, value := range []string{"/orders/new", "/orders/new?source=dashboard"} {
		target, ok := ParseCanonicalTarget(value)
		if !ok || target.Path != "/orders/new" {
			t.Fatalf("target %q = %#v, %t", value, target, ok)
		}
	}
}
