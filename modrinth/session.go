package modrinth

import (
	"encoding/json"
	"net/http"
	"time"
)

type Session struct {
	NewRequest func() (*http.Request, error)
}

func NewGetRequest(url string) (*http.Request, error) {
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	return WithUserAgent(request), nil
}

func NewGetSession(url string) Session {
	return Session{
		NewRequest: func() (*http.Request, error) {
			return NewGetRequest(url)
		},
	}
}

func (session Session) DoDecodeJSONWithRetries(retries int, data any) error {
	response, err := session.DoWithRetries(retries)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return &BadResponseError{Status: response.Status}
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
		return &BadResponseError{Status: response.Status}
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
			duration, err := RatelimitDuration(response)
			if err != nil {
				return nil, err
			}

			time.Sleep(duration)
			continue
		}

		return response, nil
	}

	return nil, &RatelimitError{Retries: retries}
}
