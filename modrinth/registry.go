package modrinth

import (
	"github.com/dmmdgm/gsmc-pack/gsmclib"
)

type ModrinthRegistry struct{}

func (registry ModrinthRegistry) FetchPackageFromFile(srcpath string, retries int) (string, gsmclib.Package, error) {
	hash, err := gsmclib.HashFileSHA1(srcpath)

	if err != nil {
		return "", gsmclib.NewUnknownPackage(), err
	}

	return registry.FetchPackageFromSHA1(hash, retries)
}

func (registry ModrinthRegistry) FetchPackageFromSHA1(hash string, retries int) (string, gsmclib.Package, error) {
	version, err := registry.FetchVersionFromSHA1(hash, retries)
	if err != nil {
		return "", gsmclib.NewUnknownPackage(), err
	}

	for _, file := range version.Files {
		if file.Hashes.SHA1 == hash {
			hash, pkg := MapVersionObjectToPackage(version, file)
			return hash, pkg, nil
		}
	}

	return "", gsmclib.NewUnknownPackage(), &BadPackageError{}
}

func (registry ModrinthRegistry) FetchPackageFromIDTag(id string, tag string, retries int) (string, gsmclib.Package, error) {
	version, err := registry.FetchVersionFromVersionID(tag, retries)
	if err != nil {
		return "", gsmclib.NewUnknownPackage(), err
	}

	for _, file := range version.Files {
		if file.Primary {
			hash, pkg := MapVersionObjectToPackage(version, file)
			return hash, pkg, nil
		}
	}

	if len(version.Files) > 0 {
		hash, pkg := MapVersionObjectToPackage(version, version.Files[0])
		return hash, pkg, nil
	}

	return "", gsmclib.NewUnknownPackage(), &BadPackageError{}
}

func (registry ModrinthRegistry) FetchPackageFromSlugTag(slug string, tag string, retries int) (string, gsmclib.Package, error) {
	projectID, err := registry.FetchProjectIDFromSlug(slug, retries)
	if err != nil {
		return "", gsmclib.NewUnknownPackage(), err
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
			hash, pkg := MapVersionObjectToPackage(version, version.Files[0])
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
