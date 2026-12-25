package modrinth

import "fmt"

type BadPackageError struct{}

type BadResponseError struct {
	Status string
}

type RatelimitError struct {
	Retries int
}

func (err *BadPackageError) Error() string {
	return "invalid package from registry"
}

func (err *BadResponseError) Error() string {
	return fmt.Sprintf("unexpected response status (%s)", err.Status)
}

func (err *RatelimitError) Error() string {
	return fmt.Sprintf("reached request ratelimit (%d retries)", err.Retries)
}
