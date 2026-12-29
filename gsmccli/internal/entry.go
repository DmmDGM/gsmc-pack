package internal

import (
	"path/filepath"
	"slices"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/metadata"
)

type Entry struct {
	Exists    bool
	ID        string
	Installed bool
	Locations []string
	Name      string
	Tracked   bool
	Types     []gsmclib.Type
	Upstream  string
}

func ListEntries(packfile gsmclib.Packfile, instance gsmclib.Instance) map[string]Entry {
	entries := map[string]Entry{}

	for hash, pkg := range packfile.Packages {
		entries[hash] = Entry{
			Exists:    false,
			ID:        "n/a",
			Installed: false,
			Locations: []string{},
			Name:      "n/a",
			Tracked:   true,
			Types:     pkg.Types,
			Upstream:  pkg.Upstream.URL,
		}
	}

	for pkgtype, directory := range instance {
		for hash, files := range directory {
			if entry, ok := entries[hash]; ok {
				if !entry.Exists {
					if metadata, err := metadata.ReadMetadata(files[0]); err == nil {
						entry.ID, entry.Name = metadata.ID, metadata.Name
					}

					entry.Exists = true
				}

				if entry.Tracked {
					if pkg, ok := packfile.Packages[hash]; ok && slices.Contains(pkg.Types, pkgtype) {
						entry.Installed = true
					}
				}

				entry.Locations = slices.Concat(entry.Locations, files)

				entries[hash] = entry
			} else {
				id, name := "n/a", filepath.Base(files[0])
				if metadata, err := metadata.ReadMetadata(files[0]); err == nil {
					id = metadata.ID
					name = metadata.Name
				}

				entries[hash] = Entry{
					Exists:    true,
					ID:        id,
					Installed: false,
					Locations: files,
					Name:      name,
					Tracked:   false,
					Types:     []gsmclib.Type{},
					Upstream:  "",
				}
			}
		}
	}

	return entries
}
