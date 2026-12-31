package modrinth

import (
	"net/http"
	"time"
)

const ClientTimeout time.Duration = 10 * time.Second

var Client *http.Client = &http.Client{
	Timeout: ClientTimeout,
}
