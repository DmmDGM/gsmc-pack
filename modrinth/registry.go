package modrinth

import (
	"fmt"

	"github.com/dmmdgm/gsmc-pack/gsmcp"
)

type ModrinthRegistry struct{}

type ProjectIDObject struct {
	ID string `json:"id"`
}

type VersionObject struct {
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

func (registry ModrinthRegistry) FetchPackageFromBinary(data []byte, retries int) (string, *gsmcp.Package, error) {
	hash := SHA1HashBinary(data)
	return registry.FetchPackageFromSHA1(hash, retries)
}

func (registry ModrinthRegistry) FetchPackageFromFile(srcpath string, retries int) (string, *gsmcp.Package, error) {
	hash, err := SHA1HashFile(srcpath)
	if err != nil {
		return "", nil, err
	}

	return registry.FetchPackageFromSHA1(hash, retries)
}

func (registry ModrinthRegistry) FetchPackageFromSHA1(hash string, retries int) (string, *gsmcp.Package, error) {
	object, err := registry.FetchVersionFromSHA1(hash, retries)
	if err != nil {
		return "", nil, err
	}

	for _, file := range object.Files {
		if file.Hashes.SHA1 == hash {
			return file.Hashes.SHA1, &gsmcp.Package{
				Environment: gsmcp.PolyEnvironment{
					Loaders:  MapModrinthLoadersToLoaders(object.Loaders),
					Shaders:  MapModrinthLoadersToShaders(object.Loaders),
					Versions: SortMinecraftVersions(object.GameVersions),
				},
				Types: MapModrinthLoadersToTypes(object.Loaders),
				Upstream: gsmcp.Upstream{
					API: gsmcp.ModrinthAPI,
					ID:  object.ProjectID,
					Tag: object.ID,
					URL: file.URL,
				},
			}, nil
		}
	}

	return "", nil, &BadPackageError{}
}

func (registry ModrinthRegistry) FetchPackageFromIDTag(id string, tag string, retries int) (string, *gsmcp.Package, error) {
	return "", nil, nil
}

func (registry ModrinthRegistry) FetchPackagesFromIDEnvironment(id string, environment gsmcp.MonoEnvironment, retries int) (map[string]gsmcp.Package, error) {
	return nil, nil
}

func (registry ModrinthRegistry) FetchPackagesFromSlugEnvironment(slug string, environment gsmcp.MonoEnvironment, retries int) (map[string]gsmcp.Package, error) {
	return nil, nil
}

func (registry ModrinthRegistry) FetchProjectIDFromSlug(slug string, retries int) (*ProjectIDObject, error) {
	var object ProjectIDObject
	url := fmt.Sprintf("https://api.modrinth.com/v2/project/%s/check", slug)
	err := NewGetSession(url).DoUnmarshalJSONWithRetries(retries, &object)
	return &object, err
}

func (registry ModrinthRegistry) FetchVersionFromSHA1(sha1 string, retries int) (*VersionObject, error) {
	var object VersionObject
	url := fmt.Sprintf("https://api.modrinth.com/v2/version_file/%s", sha1)
	err := NewGetSession(url).DoUnmarshalJSONWithRetries(retries, &object)
	return &object, err
}

func (registry ModrinthRegistry) FetchVersionFromVersionID(versionID string, retries int) (*VersionObject, error) {
	var object VersionObject
	url := fmt.Sprintf("https://api.modrinth.com/v2/version/%s", versionID)
	err := NewGetSession(url).DoUnmarshalJSONWithRetries(retries, &object)
	return &object, err
}

func (registry ModrinthRegistry) FetchVersionsFromProjectID(projectID string, retries int) ([]VersionObject, error) {
	var object []VersionObject
	url := fmt.Sprintf("https://api.modrinth.com/v2/project/%s/version", projectID)
	err := NewGetSession(url).DoUnmarshalJSONWithRetries(retries, &object)
	return object, err
}

func (registry ModrinthRegistry) TestRegistry(retries int) error {
	url := "https://staging-api.modrinth.com"
	err := NewGetSession(url).DoUntilOKWithRetries(retries)
	return err
}
