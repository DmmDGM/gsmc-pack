package modrinth

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"time"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
)

type FileObject struct {
	Hashes struct {
		SHA1 string `json:"sha1"`
	} `json:"hashes"`
	Primary bool   `json:"primary"`
	URL     string `json:"url"`
}

type ProjectIDObject struct {
	ID string `json:"id"`
}

type VersionObject struct {
	DatePublished time.Time    `json:"date_published"`
	Files         []FileObject `json:"files"`
	GameVersions  []string     `json:"game_versions"`
	ID            string       `json:"id"`
	Loaders       []string     `json:"loaders"`
	ProjectID     string       `json:"project_id"`
}

// https://docs.modrinth.com/api/operations/checkprojectvalidity/
func (registry ModrinthRegistry) FetchProjectIDFromSlug(slug string, retries int) (ProjectIDObject, error) {
	url := fmt.Sprintf("https://api.modrinth.com/v2/project/%s/check", slug)

	var projectID ProjectIDObject
	err := NewGetSession(url).DoDecodeJSONWithRetries(retries, &projectID)
	return projectID, err
}

// https://docs.modrinth.com/api/operations/versionfromhash/
func (registry ModrinthRegistry) FetchVersionFromSHA1(hash string, retries int) (VersionObject, error) {
	url := fmt.Sprintf("https://api.modrinth.com/v2/version_file/%s", hash)

	var version VersionObject
	err := NewGetSession(url).DoDecodeJSONWithRetries(retries, &version)
	return version, err
}

// https://docs.modrinth.com/api/operations/getversion/
func (registry ModrinthRegistry) FetchVersionFromVersionID(versionID string, retries int) (VersionObject, error) {
	url := fmt.Sprintf("https://api.modrinth.com/v2/version/%s", versionID)

	var version VersionObject
	err := NewGetSession(url).DoDecodeJSONWithRetries(retries, &version)
	return version, err
}

// https://docs.modrinth.com/api/operations/getprojectversions/
func (registry ModrinthRegistry) FetchVersionsFromProjectIDEnvironment(projectID string, environment gsmclib.MonoEnvironment, retries int) ([]VersionObject, error) {
	query := url.Values{}

	mversions := UnmapModrinthVersionsFromMCVersions([]gsmclib.MCVersion{environment.MCVersion})
	if len(mversions) > 0 {
		if value, err := json.Marshal(mversions); err == nil {
			query.Add("game_versions", string(value))
		}
	}

	mchangelog := false
	if value, err := json.Marshal(mchangelog); err == nil {
		query.Add("include_changelog", string(value))
	}

	mloaders := slices.Concat(
		UnmapModrinthLoadersFromLoaders([]gsmclib.Loader{environment.Loader}),
		UnmapModrinthLoadersFromShaders([]gsmclib.Shader{environment.Shader}),
	)
	if len(mloaders) > 0 {
		if value, err := json.Marshal(mloaders); err == nil {
			query.Add("loaders", string(value))
		}
	}

	url := url.URL{
		Host:     "api.modrinth.com",
		Path:     fmt.Sprintf("/v2/project/%s/version", projectID),
		RawQuery: query.Encode(),
		Scheme:   "https",
	}

	var version []VersionObject
	err := NewGetSession(url.String()).DoDecodeJSONWithRetries(retries, &version)
	slices.SortFunc(version, func(a, b VersionObject) int { return b.DatePublished.Compare(a.DatePublished) })
	return version, err
}
