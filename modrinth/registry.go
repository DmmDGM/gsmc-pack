package modrinth

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"

	"github.com/dmmdgm/gsmc-pack/gsmcp"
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
	Files        []FileObject `json:"files"`
	GameVersions []string     `json:"game_versions"`
	ID           string       `json:"id"`
	Loaders      []string     `json:"loaders"`
	ProjectID    string       `json:"project_id"`
}

func (registry ModrinthRegistry) FetchPackageFromBinary(data []byte, retries int) (string, gsmcp.Package, error) {
	hash := SHA1HashBinary(data)

	return registry.FetchPackageFromSHA1(hash, retries)
}

func (registry ModrinthRegistry) FetchPackageFromFile(srcpath string, retries int) (string, gsmcp.Package, error) {
	hash, err := SHA1HashFile(srcpath)
	if err != nil {
		return "", gsmcp.Package{}, err
	}

	return registry.FetchPackageFromSHA1(hash, retries)
}

func (registry ModrinthRegistry) FetchPackageFromSHA1(hash string, retries int) (string, gsmcp.Package, error) {
	version, err := registry.FetchVersionFromSHA1(hash, retries)
	if err != nil {
		return "", gsmcp.Package{}, err
	}

	for _, file := range version.Files {
		if file.Hashes.SHA1 == hash {
			hash, pkg := PackageVersionObject(version, file)
			return hash, pkg, nil
		}
	}

	return "", gsmcp.Package{}, &BadPackageError{}
}

func (registry ModrinthRegistry) FetchPackageFromIDTag(id string, tag string, retries int) (string, gsmcp.Package, error) {
	version, err := registry.FetchVersionFromVersionID(tag, retries)
	if err != nil {
		return "", gsmcp.Package{}, err
	}

	for _, file := range version.Files {
		if file.Primary {
			hash, pkg := PackageVersionObject(version, file)
			return hash, pkg, nil
		}
	}

	if len(version.Files) > 0 {
		file := version.Files[0]
		hash, pkg := PackageVersionObject(version, file)
		return hash, pkg, nil
	}

	return "", gsmcp.Package{}, &BadPackageError{}
}

func (registry ModrinthRegistry) FetchPackagesFromIDEnvironment(id string, environment gsmcp.MonoEnvironment, retries int) (map[string]gsmcp.Package, error) {
	versions, err := registry.FetchVersionsFromProjectIDEnvironment(id, environment, retries)
	if err != nil {
		return map[string]gsmcp.Package{}, err
	}

	pkgs := make(map[string]gsmcp.Package)

VersionMap:
	for _, version := range versions {
		for _, file := range version.Files {
			if file.Primary {
				hash, pkg := PackageVersionObject(version, file)
				pkgs[hash] = pkg
				continue VersionMap
			}
		}

		if len(version.Files) > 0 {
			file := version.Files[0]
			hash, pkg := PackageVersionObject(version, file)
			pkgs[hash] = pkg
			continue VersionMap
		}
	}

	return pkgs, nil
}

func (registry ModrinthRegistry) FetchPackagesFromSlugEnvironment(slug string, environment gsmcp.MonoEnvironment, retries int) (map[string]gsmcp.Package, error) {
	projectID, err := registry.FetchProjectIDFromSlug(slug, retries)
	if err != nil {
		return map[string]gsmcp.Package{}, nil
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

func (registry ModrinthRegistry) FetchVersionsFromProjectIDEnvironment(projectID string, environment gsmcp.MonoEnvironment, retries int) ([]VersionObject, error) {
	query := url.Values{}

	mcversion := []string{environment.Version}
	if value, err := json.Marshal(mcversion); err != nil {
		return []VersionObject{}, err
	} else {
		query.Add("game_versions", string(value))
	}

	loaders := MapModrinthLoadersFromLoaders([]gsmcp.Loader{environment.Loader})
	shaders := MapModrinthLoadersFromShaders([]gsmcp.Shader{environment.Shader})
	mloaders := slices.Concat(loaders, shaders)
	if mloaders == nil {
		mloaders = []string{}
	}
	if value, err := json.Marshal(mloaders); err != nil {
		return []VersionObject{}, err
	} else {
		query.Add("loaders", string(value))
	}

	changelog := false
	if value, err := json.Marshal(changelog); err != nil {
		return []VersionObject{}, err
	} else {
		query.Add("include_changelog", string(value))
	}

	url := url.URL{
		Host:     "api.modrinth.com",
		Path:     fmt.Sprintf("/v2/project/%s/version", projectID),
		RawQuery: query.Encode(),
		Scheme:   "https",
	}

	fmt.Println(url.String())
	var version []VersionObject
	err := NewGetSession(url.String()).DoUnmarshalJSONWithRetries(retries, &version)
	return version, err
}

func (registry ModrinthRegistry) TestRegistry(retries int) error {
	url := "https://staging-api.modrinth.com"

	return NewGetSession(url).DoUntilOKWithRetries(retries)
}
