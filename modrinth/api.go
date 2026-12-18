package modrinth

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/dmmdgm/gsmc-pack/gsmcp"
)

func ProjectFromProjectIdUrl(projectId string) string {
	return fmt.Sprintf("https://api.modrinth.com/v2/project/%s/version", projectId)
}

func ProjectIdFromSlugUrl(slug string) string {
	return fmt.Sprintf("https://api.modrinth.com/v2/project/%s/check", slug)
}

func TestStaging(attempts int) (bool, error) {
	url := "https://staging-api.modrinth.com"
	newRequest := func() (*http.Request, error) {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, err
		}

		req.Header = http.Header{
			"User-Agent": {UserAgent()},
		}

		return req, err
	}

	client := http.Client{}
	resp, err := DoWithRatelimit(&client, newRequest, attempts)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK, nil
}

func UserAgent() string {
	return fmt.Sprintf("dmmdgm/gsmc-pack/%s (dmmdgm@dmmdgm.dev)", gsmcp.BuildVersion)
}

type VersionData struct {
	Files []struct {
		Hashes struct {
			SHA1 string `json:"sha1"`
		} `json:"hashes"`
		Primary bool   `json:"primary"`
		URL     string `json:"url"`
	} `json:"files"`
	GameVersions []string `json:"game_versions"`
	ID           string   `json:"id"`
	Loaders      []string `json:"loaders"`
	ProjectID    string   `json:"project_id"`
}

func VersionFromSha1(sha1 string, attempts int) (*VersionData, error) {
	url := fmt.Sprintf("https://api.modrinth.com/v2/version_file/%s", sha1)
	newRequest := func() (*http.Request, error) {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, err
		}

		req.Header = http.Header{
			"User-Agent": {UserAgent()},
		}

		return req, err
	}

	client := http.Client{}
	resp, err := DoWithRatelimit(&client, newRequest, attempts)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected response status: %s", resp.Status)
	}

	var data VersionData
	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return nil, err
	}

	return &data, nil
}

func VersionFromVersionIdUrl(versionId string) string {
	return fmt.Sprintf("https://api.modrinth.com/v2/version/%s", versionId)
}
