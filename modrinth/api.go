package modrinth

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
)

// https://docs.modrinth.com/api/operations/checkprojectvalidity/
func ProjectID(slug string, retries int) (ProjectIDObject, error) {
	url := fmt.Sprintf("https://api.modrinth.com/v2/project/%s/check", slug)

	var projectID ProjectIDObject
	err := NewGetSession(url).DoDecodeJSONWithRetries(retries, &projectID)
	return projectID, err
}

// https://docs.modrinth.com/api/operations/getprojectversions/
func ProjectVersions(projectID string, environment gsmclib.MonoEnvironment, retries int) ([]VersionObject, error) {
	query := url.Values{}

	mcversions := xslices.Ensure(xslices.MapperFunc([]gsmclib.MCVersion{environment.MCVersion}, MCVersionUnmapper))
	if len(mcversions) > 0 {
		if value, err := json.Marshal(mcversions); err == nil {
			query.Add("game_versions", string(value))
		}
	}

	mchangelog := false
	if value, err := json.Marshal(mchangelog); err == nil {
		query.Add("include_changelog", string(value))
	}

	loaders := xslices.Ensure(xslices.Mapper([]gsmclib.Loader{environment.Loader}, LoaderUnmapper))
	shaders := xslices.Ensure(xslices.Mapper([]gsmclib.Shader{environment.Shader}, ShaderUnmapper))
	if mloaders := slices.Concat(loaders, shaders); len(mloaders) > 0 {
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

// https://docs.modrinth.com/api/operations/getversion/
func Version(versionID string, retries int) (VersionObject, error) {
	url := fmt.Sprintf("https://api.modrinth.com/v2/version/%s", versionID)

	var version VersionObject
	err := NewGetSession(url).DoDecodeJSONWithRetries(retries, &version)
	return version, err
}

// https://docs.modrinth.com/api/operations/versionfromhash/
func VersionFile(hash string, retries int) (VersionObject, error) {
	url := fmt.Sprintf("https://api.modrinth.com/v2/version_file/%s", hash)

	var version VersionObject
	err := NewGetSession(url).DoDecodeJSONWithRetries(retries, &version)
	return version, err
}
