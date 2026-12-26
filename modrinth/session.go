package modrinth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
)

type Session struct {
	NewRequest func() (*http.Request, error)
}

const (
	ClientTimeout time.Duration = 10 * time.Second
)

var (
	Client = &http.Client{
		Timeout: ClientTimeout,
	}
	UserAgent = fmt.Sprintf("dmmdgm/gsmc-pack/%s (dmmdgm@dmmdgm.dev)", gsmclib.BuildVersion)
)

func NewGetRequest(url string) (*http.Request, error) {
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	request.Header = http.Header{
		"User-Agent": {UserAgent},
	}

	return request, nil
}

func NewGetSession(url string) Session {
	return Session{
		NewRequest: func() (*http.Request, error) {
			return NewGetRequest(url)
		},
	}
}

func (session Session) DoUnmarshalJSONWithRetries(retries int, data any) error {
	response, err := session.DoWithRetries(retries)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return &BadResponseError{
			Status: response.Status,
		}
	}

	return json.NewDecoder(response.Body).Decode(data)
}

func (session Session) DoUntilOKWithRetries(retries int) error {
	response, err := session.DoWithRetries(retries)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if !(200 <= response.StatusCode && response.StatusCode <= 299) {
		return &BadResponseError{
			Status: response.Status,
		}
	}

	return nil
}

func (session Session) DoWithRetries(retries int) (*http.Response, error) {
	for range retries {
		request, err := session.NewRequest()
		if err != nil {
			return nil, err
		}

		response, err := Client.Do(request)
		if err != nil {
			return nil, err
		}

		if response.StatusCode == http.StatusTooManyRequests {
			duration, err := ParseRatelimitDuration(response)
			if err != nil {
				return nil, err
			}

			time.Sleep(duration)
			continue
		}

		return response, nil
	}

	return nil, &RatelimitError{
		Retries: retries,
	}
}
