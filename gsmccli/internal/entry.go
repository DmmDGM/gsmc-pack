package internal

import (
	"slices"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
	"github.com/dmmdgm/gsmc-pack/metadata/reader"
)

type Entry struct {
	Installed bool
	Locations []string
	Metadata  *metadata.Metadata
	Package   *gsmclib.Package
	Srcpath   string
}

func Entries(packfile gsmclib.Packfile, instance gsmclib.Instance) map[string]Entry {
	entries := map[string]Entry{}

	for hash, pkg := range packfile.Packages {
		entries[hash] = Entry{
			Installed: false,
			Locations: []string{},
			Metadata:  nil,
			Package:   &pkg,
			Srcpath:   "",
		}
	}

	for pkgtype, directory := range instance {
		for hash, entrypaths := range directory {
			if entry, ok := entries[hash]; ok {
				if !entry.Installed && entry.Package != nil {
					entry.Installed = pkgtype.Which(entry.Package.Types) != gsmclib.UnknownType
				}

				entry.Locations = slices.Concat(entry.Locations, entrypaths)

				if entry.Metadata == nil {
					for _, entrypath := range entrypaths {
						if metadata, err := reader.MetadataReader.Read(entrypath); err == nil {
							entry.Metadata = &metadata
							break
						}
					}
				}

				entries[hash] = entry
			} else {
				entry = Entry{
					Installed: false,
					Locations: entrypaths,
					Metadata:  nil,
					Package:   nil,
					Srcpath:   "",
				}

				for _, entrypath := range entrypaths {
					if metadata, err := reader.MetadataReader.Read(entrypath); err == nil {
						entry.Metadata = &metadata
						entry.Srcpath = entrypath
						break
					}
				}

				entries[hash] = entry
			}
		}
	}

	return entries
}
