package useragent

import (
	"testing"

	"gitlab.skypicker.com/go/useragent"
)

// FromModule generated UserAgent based on debug.ReadBuildInfo.
// If no build info available (e.g. in tests) the error will be returned.
func FromModule() (UserAgent, error) {
	return useragent.FromModule()
}

// Testing is a helper constructor to help with building UserAgent for tests.
func Testing(t testing.TB) UserAgent {
	t.Helper()
	return useragent.Testing(t)
}
