package modrinth

import (
	"net/http"
	"strconv"
	"time"
)

func ParseRatelimitDuration(resp *http.Response) (time.Duration, error) {
	duration, err := strconv.ParseInt(resp.Header.Get("X-Ratelimit-Reset"), 10, 0)
	return time.Duration(duration) * time.Second, err
}
