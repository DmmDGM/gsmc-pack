package modrinth

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
)

var UserAgent = fmt.Sprintf("dmmdgm/gsmc-pack/%s (dmmdgm@dmmdgm.dev)", gsmclib.BuildVersion)

func RatelimitDuration(response *http.Response) (time.Duration, error) {
	duration, err := strconv.ParseInt(response.Header.Get("X-Ratelimit-Reset"), 10, 0)
	return time.Duration(duration) * time.Second, err
}

func WithUserAgent(request *http.Request) *http.Request {
	request.Header = http.Header{
		"User-Agent": []string{UserAgent},
	}

	return request
}
