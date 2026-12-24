package modrinth

import "fmt"

type BadResponseError struct {
	Status string
}

type BadPackageError struct{}

type RatelimitError struct {
	Retries int
}

func (err *BadResponseError) Error() string {
	return fmt.Sprintf("unexpected response status (%s)", err.Status)
}

func (err *BadPackageError) Error() string {
	return "invalid package from registry"
}

func (err *RatelimitError) Error() string {
	return fmt.Sprintf("request ratelimited (%d retries)", err.Retries)
}
