package internal

import (
	"slices"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
	"github.com/dmmdgm/gsmc-pack/metadata/reader"
	"github.com/dmmdgm/gsmc-pack/utility/xmaps"
)

type Entry struct {
	Installed bool
	Locations []string
	Metadata  *metadata.Metadata
	Package   *gsmclib.Package
}

type Entries map[string]Entry

func ReadEntries(packfile gsmclib.Packfile, instance gsmclib.Instance) Entries {
	entries := map[string]Entry{}

	for hash, pkg := range packfile.Packages {
		entries[hash] = Entry{
			Installed: false,
			Locations: []string{},
			Metadata:  nil,
			Package:   &pkg,
		}
	}

	for pkgtype, directory := range instance {
		for hash, paths := range directory {
			if entry, ok := entries[hash]; ok {
				if entry.Package != nil && !entry.Installed {
					entry.Installed = pkgtype.Which(entry.Package.Types) != gsmclib.UnknownType
				}

				entry.Locations = slices.Concat(entry.Locations, paths)

				if entry.Metadata == nil {
					for _, file := range paths {
						if metadata, err := reader.MetadataReader.Read(file); err == nil {
							entry.Metadata = &metadata
							break
						}
					}
				}

				entries[hash] = entry
			} else {
				entry = Entry{
					Installed: false,
					Locations: paths,
					Metadata:  nil,
					Package:   nil,
				}

				for _, file := range paths {
					if metadata, err := reader.MetadataReader.Read(file); err == nil {
						entry.Metadata = &metadata
						break
					}
				}

				entries[hash] = entry
			}
		}
	}

	return entries
}

func (entries Entries) Found() Entries {
	selector := func(entry Entry) bool { return len(entry.Locations) > 0 }
	return xmaps.SelectFunc(entries, selector)
}

func (entries Entries) Installed() Entries {
	selector := func(entry Entry) bool { return entry.Package != nil && entry.Installed }
	return xmaps.SelectFunc(entries, selector)
}

func (entries Entries) NotInstalled() Entries {
	selector := func(entry Entry) bool { return entry.Package != nil && !entry.Installed }
	return xmaps.SelectFunc(entries, selector)
}

func (entries Entries) Tracked() Entries {
	selector := func(entry Entry) bool { return entry.Package != nil }
	return xmaps.SelectFunc(entries, selector)
}

func (entries Entries) Untracked() Entries {
	selector := func(entry Entry) bool { return entry.Package == nil }
	return xmaps.SelectFunc(entries, selector)
}

func (entries Entries) WithLoader(loader gsmclib.Loader) Entries {
	selector := func(entry Entry) bool {
		return entry.Package != nil && loader.Which(entry.Package.Environment.Loaders) != gsmclib.UnknownLoader
	}
	return xmaps.SelectFunc(entries, selector)
}

func (entries Entries) WithMCVersion(mcversion gsmclib.MCVersion) Entries {
	selector := func(entry Entry) bool {
		return entry.Package != nil && mcversion.Which(entry.Package.Environment.MCVersions) != gsmclib.UnknownMCVersion
	}
	return xmaps.SelectFunc(entries, selector)
}

func (entries Entries) WithShader(shader gsmclib.Shader) Entries {
	selector := func(entry Entry) bool {
		return entry.Package != nil && shader.Which(entry.Package.Environment.Shaders) != gsmclib.UnknownShader
	}
	return xmaps.SelectFunc(entries, selector)
}

func (entries Entries) WithType(pkgtype gsmclib.Type) Entries {
	selector := func(entry Entry) bool {
		return entry.Package != nil && pkgtype.Which(entry.Package.Types) != gsmclib.UnknownType
	}
	return xmaps.SelectFunc(entries, selector)
}
