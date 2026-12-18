package modrinth

import (
	"errors"
	"net/http"
	"strconv"
	"time"
)

func DoWithRatelimit(client *http.Client, newRequest func() (*http.Request, error), attempts int) (*http.Response, error) {
	for range attempts {
		req, err := newRequest()
		if err != nil {
			return nil, err
		}

		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			timeout, err := RatelimitTimeout(resp)
			if err != nil {
				return nil, err
			}

			time.Sleep(time.Duration(timeout) * time.Second)
			continue
		}

		return resp, nil
	}

	return nil, errors.New("ratelimit retry attempts exhausted")
}

func RatelimitTimeout(resp *http.Response) (int, error) {
	value := resp.Header.Get("X-Ratelimit-Reset")
	timeout, err := strconv.ParseInt(value, 10, 0)
	if err != nil {
		return 0, err
	}

	return int(timeout), nil
}
