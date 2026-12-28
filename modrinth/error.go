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
	return "bad package from registry"
}

func (err *BadResponseError) Error() string {
	return fmt.Sprintf("bad response from registry (%s)", err.Status)
}

func (err *RatelimitError) Error() string {
	return fmt.Sprintf("request ratelimit reached (%d retries)", err.Retries)
}
