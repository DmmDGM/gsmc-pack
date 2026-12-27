package modrinth

import (
	"net/http"
	"strconv"
	"time"
)

func ParseRatelimitDuration(resp *http.Response) (time.Duration, error) {
	value := resp.Header.Get("X-Ratelimit-Reset")

	duration, err := strconv.ParseInt(value, 10, 0)
	return time.Duration(duration) * time.Second, err
}
