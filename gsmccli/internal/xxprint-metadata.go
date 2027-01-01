package internal

import (
	"maps"
	"path/filepath"
	"slices"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
	"github.com/dmmdgm/gsmc-pack/utility/xstrings"
)

func XxprintMetadata(hash, srcpath string, metadata metadata.Metadata, instance gsmclib.Instance) {
	name, id := metadata.Name, xstrings.Or(metadata.ID, "n/a")
	if name == "" {
		name = xstrings.Or(filepath.Base(srcpath), "N/A")
	}
	Hprintf("Name:", 1, 13, "%s <%s>\n", name, id)

	authors := xslices.Ensure(metadata.Authors, "(no author)")
	HprintSlice("Authors:", 1, 13, authors, 10)

	description := xstrings.Or(metadata.Description, "(no description)")
	Hprintf("Description:", 1, 13, "%s\n", description)

	Hprintf("Hash:", 1, 13, "%s (SHA1)\n", hash)

	locations := xslices.Ensure(slices.Concat(slices.Collect(maps.Values(instance[hash]))...), "(not in instance)")
	HprintSlice("Locations:", 1, 13, locations, 1)

	version := xstrings.Or(metadata.Version, "(no version)")
	Hprintf("Version:", 1, 13, "%s\n", version)
}
