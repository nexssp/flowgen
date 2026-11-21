package errsource

import "errors"

var ErrDependency = errors.New("dependency failed")

type DependencyError struct {
	Code string
}

func (err *DependencyError) Error() string {
	return "dependency error: " + err.Code
}
