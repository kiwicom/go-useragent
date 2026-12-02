// Package useragent provides tools to work with user agent strings as used in Kiwi.com
package useragent

import (
	"gitlab.skypicker.com/go/useragent"
)

// ErrInvalidFormat is returned when the regex parse fails. This means the User Agent did not adhere to RFC-22 rules.
var ErrInvalidFormat = useragent.ErrInvalidFormat

// Parse parses userAgent string according to RFC-22 rules.
func Parse(userAgent string) (UserAgent, error) {
	return useragent.Parse(userAgent)
}
