package useragent

import "gitlab.skypicker.com/go/useragent"

var (
	// ErrNameInvalid is returned if the appName contains any whitespace characters
	ErrNameInvalid = useragent.ErrNameInvalid
	// ErrVersionInvalid is returned if the version contains any whitespace characters
	ErrVersionInvalid = useragent.ErrVersionInvalid
	// ErrEnvironmentInvalid is returned if the environment contains any whitespace characters
	ErrEnvironmentInvalid = useragent.ErrEnvironmentInvalid
)
