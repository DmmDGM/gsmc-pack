package auxiliary

import (
	"maps"
	"slices"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
	"github.com/dmmdgm/gsmc-pack/metadata/reader"
)

type Entry struct {
	Compatible bool
	Filepath   string
	Installed  bool
	Locations  []string
	Metadata   *metadata.Metadata
	Package    *gsmclib.Package
}

func Entries(instance gsmclib.Instance, packfile gsmclib.Packfile) map[string]Entry {
	entries := map[string]Entry{}

	for hash, pkg := range packfile.Packages {
		loaderOK := slices.Contains(pkg.Environment.Loaders, packfile.Environment.Loader) || len(pkg.Environment.Loaders) == 0
		mcversionOK := slices.Contains(pkg.Environment.MCVersions, packfile.Environment.MCVersion) || len(pkg.Environment.MCVersions) == 0
		shaderOK := slices.Contains(pkg.Environment.Shaders, packfile.Environment.Shader) || len(pkg.Environment.Shaders) == 0
		entries[hash] = Entry{Compatible: loaderOK && mcversionOK && shaderOK, Package: &pkg}
	}

	for hash, dirs := range instance {
		entry := entries[hash]

		if locations := slices.Concat(slices.Collect(maps.Values(dirs))...); len(locations) > 0 {
			entry.Filepath = locations[0]
			entry.Locations = locations
			if metadata, err := reader.MetadataReader.Read(locations[0]); err == nil {
				entry.Metadata = &metadata
			}
		}

		if !entry.Installed && entry.Package != nil {
			for _, pkgtype := range entry.Package.Types {
				if dirpath, ok := DirpathMapper[pkgtype]; ok {
					if filenames, ok := dirs[dirpath]; ok && len(filenames) > 0 {
						entry.Installed = true
						break
					}
				}
			}
		}

		entries[hash] = entry
	}

	return entries
}
