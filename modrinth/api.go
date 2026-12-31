package modrinth

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
)

func Package(version VersionObject, file FileObject) (string, gsmclib.Package) {
	return file.Hashes.SHA1, gsmclib.Package{
		Environment: gsmclib.PolyEnvironment{
			Loaders:    xslices.Ensure(xslices.Mapper(version.Loaders, LoaderMapper), gsmclib.AnyLoader),
			MCVersions: xslices.Ensure(xslices.MapperFunc(version.GameVersions, MCVersionMapper), gsmclib.AnyMCVersion),
			Shaders:    xslices.Ensure(xslices.Mapper(version.Loaders, ShaderMapper), gsmclib.AnyShader),
		},
		Types:    xslices.Ensure(xslices.MapperFunc(version.Loaders, PkgtypeMapper), gsmclib.AnyType),
		Upstream: gsmclib.Upstream{API: gsmclib.ModrinthAPI, ID: version.ProjectID, Tag: version.ID, URL: file.URL},
	}
}

// https://docs.modrinth.com/api/operations/checkprojectvalidity/
func ProjectID(slug string, retries int) (ProjectIDObject, error) {
	var projectID ProjectIDObject
	url := fmt.Sprintf("https://api.modrinth.com/v2/project/%s/check", slug)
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

	var version []VersionObject
	url := url.URL{
		Host:     "api.modrinth.com",
		Path:     fmt.Sprintf("/v2/project/%s/version", projectID),
		RawQuery: query.Encode(),
		Scheme:   "https",
	}
	err := NewGetSession(url.String()).DoDecodeJSONWithRetries(retries, &version)
	slices.SortFunc(version, func(a, b VersionObject) int { return b.DatePublished.Compare(a.DatePublished) })
	return version, err
}

// https://docs.modrinth.com/api/operations/getversion/
func Version(versionID string, retries int) (VersionObject, error) {
	var version VersionObject
	url := fmt.Sprintf("https://api.modrinth.com/v2/version/%s", versionID)
	err := NewGetSession(url).DoDecodeJSONWithRetries(retries, &version)
	return version, err
}

// https://docs.modrinth.com/api/operations/versionfromhash/
func VersionFile(hash string, retries int) (VersionObject, error) {
	var version VersionObject
	url := fmt.Sprintf("https://api.modrinth.com/v2/version_file/%s", hash)
	err := NewGetSession(url).DoDecodeJSONWithRetries(retries, &version)
	return version, err
}
