package internal

import (
	"slices"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/metadata"
	"github.com/dmmdgm/gsmc-pack/utility"
)

type Entry struct {
	Found     bool
	Installed bool
	Locations []string
	Metadata  metadata.Metadata
	Package   gsmclib.Package
	Tracked   bool
}

func ListEntries(packfile gsmclib.Packfile, instance gsmclib.Instance) map[string]Entry {
	entries := map[string]Entry{}

	for hash, pkg := range packfile.Packages {
		entries[hash] = Entry{
			Found:     false,
			Installed: false,
			Locations: []string{},
			Metadata:  metadata.NewUnknownMetadata(""),
			Package:   pkg,
			Tracked:   true,
		}
	}

	for pkgtype, directory := range instance {
		for hash, files := range directory {
			if entry, ok := entries[hash]; ok {
				if entry.Tracked && !entry.Installed {
					entry.Installed = utility.ContainsSlice(entry.Package.Types, pkgtype, gsmclib.AnyType)
				}

				entry.Locations = slices.Concat(entry.Locations, files)

				if !entry.Found {
					entry.Found = true

					for _, file := range files {
						if metadata, err := metadata.ReadMetadata(file); err == nil {
							entry.Metadata = metadata
							break
						}
					}
				}

				entries[hash] = entry
			} else {
				entry = Entry{
					Found:     true,
					Installed: false,
					Locations: files,
					Metadata:  metadata.NewUnknownMetadata(""),
					Package:   gsmclib.NewUnknownPackage(),
					Tracked:   false,
				}

				for _, file := range files {
					if metadata, err := metadata.ReadMetadata(file); err == nil {
						entry.Metadata = metadata
						break
					}
				}

				entries[hash] = entry
			}
		}
	}

	return entries
}
