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

type ModrinthRegistry struct{}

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

func (registry ModrinthRegistry) FetchPackageFromBinary(data []byte, retries int) (string, gsmclib.Package, error) {
	hash := gsmclib.HashBinarySHA1(data)

	return registry.FetchPackageFromSHA1(hash, retries)
}

func (registry ModrinthRegistry) FetchPackageFromFile(srcpath string, retries int) (string, gsmclib.Package, error) {
	hash, err := gsmclib.HashFileSHA1(srcpath)
	if err != nil {
		return "", gsmclib.InitUnknownPackage(), err
	}

	return registry.FetchPackageFromSHA1(hash, retries)
}

func (registry ModrinthRegistry) FetchPackageFromSHA1(hash string, retries int) (string, gsmclib.Package, error) {
	version, err := registry.FetchVersionFromSHA1(hash, retries)
	if err != nil {
		return "", gsmclib.InitUnknownPackage(), err
	}

	for _, file := range version.Files {
		if file.Hashes.SHA1 == hash {
			hash, pkg := MapVersionObjectToPackage(version, file)
			return hash, pkg, nil
		}
	}

	return "", gsmclib.InitUnknownPackage(), &BadPackageError{}
}

func (registry ModrinthRegistry) FetchPackageFromIDTag(id string, tag string, retries int) (string, gsmclib.Package, error) {
	version, err := registry.FetchVersionFromVersionID(tag, retries)
	if err != nil {
		return "", gsmclib.InitUnknownPackage(), err
	}

	for _, file := range version.Files {
		if file.Primary {
			hash, pkg := MapVersionObjectToPackage(version, file)
			return hash, pkg, nil
		}
	}

	if len(version.Files) > 0 {
		file := version.Files[0]
		hash, pkg := MapVersionObjectToPackage(version, file)
		return hash, pkg, nil
	}

	return "", gsmclib.InitUnknownPackage(), &BadPackageError{}
}

func (registry ModrinthRegistry) FetchPackageFromSlugTag(slug string, tag string, retries int) (string, gsmclib.Package, error) {
	projectID, err := registry.FetchProjectIDFromSlug(slug, retries)
	if err != nil {
		return "", gsmclib.InitUnknownPackage(), err
	}

	return registry.FetchPackageFromIDTag(projectID.ID, tag, retries)
}

func (registry ModrinthRegistry) FetchPackagesFromIDEnvironment(id string, environment gsmclib.MonoEnvironment, retries int) ([]string, map[string]gsmclib.Package, error) {
	versions, err := registry.FetchVersionsFromProjectIDEnvironment(id, environment, retries)
	if err != nil {
		return nil, nil, err
	}

	var hashes []string
	pkgs := map[string]gsmclib.Package{}

VersionLoop:
	for _, version := range versions {
		for _, file := range version.Files {
			if file.Primary {
				hash, pkg := MapVersionObjectToPackage(version, file)
				hashes = append(hashes, hash)
				pkgs[hash] = pkg
				continue VersionLoop
			}
		}

		if len(version.Files) > 0 {
			file := version.Files[0]
			hash, pkg := MapVersionObjectToPackage(version, file)
			hashes = append(hashes, hash)
			pkgs[hash] = pkg
			continue VersionLoop
		}
	}

	return hashes, pkgs, nil
}

func (registry ModrinthRegistry) FetchPackagesFromSlugEnvironment(slug string, environment gsmclib.MonoEnvironment, retries int) ([]string, map[string]gsmclib.Package, error) {
	projectID, err := registry.FetchProjectIDFromSlug(slug, retries)
	if err != nil {
		return nil, nil, err
	}

	return registry.FetchPackagesFromIDEnvironment(projectID.ID, environment, retries)
}

func (registry ModrinthRegistry) FetchProjectIDFromSlug(slug string, retries int) (ProjectIDObject, error) {
	url := fmt.Sprintf("https://api.modrinth.com/v2/project/%s/check", slug)

	var projectID ProjectIDObject
	err := NewGetSession(url).DoUnmarshalJSONWithRetries(retries, &projectID)
	return projectID, err
}

func (registry ModrinthRegistry) FetchVersionFromSHA1(hash string, retries int) (VersionObject, error) {
	url := fmt.Sprintf("https://api.modrinth.com/v2/version_file/%s", hash)

	var version VersionObject
	err := NewGetSession(url).DoUnmarshalJSONWithRetries(retries, &version)
	return version, err
}

func (registry ModrinthRegistry) FetchVersionFromVersionID(versionID string, retries int) (VersionObject, error) {
	url := fmt.Sprintf("https://api.modrinth.com/v2/version/%s", versionID)

	var version VersionObject
	err := NewGetSession(url).DoUnmarshalJSONWithRetries(retries, &version)
	return version, err
}

func (registry ModrinthRegistry) FetchVersionsFromProjectIDEnvironment(projectID string, environment gsmclib.MonoEnvironment, retries int) ([]VersionObject, error) {
	query := url.Values{}

	mversions := MapModrinthVersionsFromMCVersions([]gsmclib.MCVersion{environment.MCVersion})
	if mversions == nil {
		mversions = []string{}
	}
	if value, err := json.Marshal(mversions); err != nil {
		return nil, err
	} else {
		query.Add("game_versions", string(value))
	}

	loaders := MapModrinthLoadersFromLoaders([]gsmclib.Loader{environment.Loader})
	shaders := MapModrinthLoadersFromShaders([]gsmclib.Shader{environment.Shader})
	mloaders := slices.Concat(loaders, shaders)
	if mloaders == nil {
		mloaders = []string{}
	}
	if value, err := json.Marshal(mloaders); err != nil {
		return nil, err
	} else {
		query.Add("loaders", string(value))
	}

	changelog := false
	if value, err := json.Marshal(changelog); err != nil {
		return nil, err
	} else {
		query.Add("include_changelog", string(value))
	}

	url := url.URL{
		Host:     "api.modrinth.com",
		Path:     fmt.Sprintf("/v2/project/%s/version", projectID),
		RawQuery: query.Encode(),
		Scheme:   "https",
	}

	var version []VersionObject
	err := NewGetSession(url.String()).DoUnmarshalJSONWithRetries(retries, &version)
	slices.SortFunc(version, func(a, b VersionObject) int { return b.DatePublished.Compare(a.DatePublished) })
	return version, err
}

func (registry ModrinthRegistry) TestRegistry(retries int) error {
	url := "https://staging-api.modrinth.com"

	return NewGetSession(url).DoUntilOKWithRetries(retries)
}
