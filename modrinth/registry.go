package modrinth

import (
	"github.com/dmmdgm/gsmc-pack/gsmclib"
)

type ModrinthRegistry struct{}

func (registry ModrinthRegistry) File(srcpath string, retries int) (string, gsmclib.Package, error) {
	hash, err := gsmclib.HashPackage(srcpath)
	if err != nil {
		return "", gsmclib.NewUnknownPackage(), err
	}

	version, err := VersionFile(hash, retries)
	if err != nil {
		return "", gsmclib.NewUnknownPackage(), err
	}

	for _, file := range version.Files {
		if file.Hashes.SHA1 == hash {
			hash, pkg := Package(version, file)
			return hash, pkg, nil
		}
	}

	return "", gsmclib.NewUnknownPackage(), &BadPackageError{}
}

func (registry ModrinthRegistry) IDEnvironment(id string, environment gsmclib.MonoEnvironment, retries int) ([]string, map[string]gsmclib.Package, error) {
	versions, err := ProjectVersions(id, environment, retries)
	if err != nil {
		return nil, nil, err
	}

	var hashes []string
	pkgs := map[string]gsmclib.Package{}

VersionLoop:
	for _, version := range versions {
		for _, file := range version.Files {
			if file.Primary {
				hash, pkg := Package(version, file)
				hashes, pkgs[hash] = append(hashes, hash), pkg
				continue VersionLoop
			}
		}

		if len(version.Files) > 0 {
			hash, pkg := Package(version, version.Files[0])
			hashes, pkgs[hash] = append(hashes, hash), pkg
			continue VersionLoop
		}
	}

	return hashes, pkgs, nil
}

func (registry ModrinthRegistry) IDTag(id string, tag string, retries int) (string, gsmclib.Package, error) {
	version, err := Version(tag, retries)
	if err != nil {
		return "", gsmclib.NewUnknownPackage(), err
	}

	for _, file := range version.Files {
		if file.Primary {
			hash, pkg := Package(version, file)
			return hash, pkg, nil
		}
	}

	if len(version.Files) > 0 {
		hash, pkg := Package(version, version.Files[0])
		return hash, pkg, nil
	}

	return "", gsmclib.NewUnknownPackage(), &BadPackageError{}
}

func (registry ModrinthRegistry) SlugEnvironment(slug string, environment gsmclib.MonoEnvironment, retries int) ([]string, map[string]gsmclib.Package, error) {
	projectID, err := ProjectID(slug, retries)
	if err != nil {
		return nil, nil, err
	}

	return registry.IDEnvironment(projectID.ID, environment, retries)
}

func (registry ModrinthRegistry) SlugTag(slug string, tag string, retries int) (string, gsmclib.Package, error) {
	projectID, err := ProjectID(slug, retries)
	if err != nil {
		return "", gsmclib.NewUnknownPackage(), err
	}

	return registry.IDTag(projectID.ID, tag, retries)
}
