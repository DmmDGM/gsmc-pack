package internal

import (
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
	"github.com/dmmdgm/gsmc-pack/utility/xstrings"
)

func XxprintMetadata(hash string, tracked, installed bool, metadata metadata.Metadata, srcpath string, locations []string) {
	name, id := metadata.Name, xstrings.Or(metadata.ID, "n/a")
	if name == "" {
		name = xstrings.Or(filepath.Base(srcpath), "N/A")
	}
	Hprintf("Name:", 1, 13, "%s <%s>\n", name, id)

	authors := xslices.Ensure(metadata.Authors, "(no author)")
	HprintSlice("Authors:", 1, 13, authors, 10)

	description := xstrings.Or(metadata.Description, "(no description)")
	Hprintf("Description:", 1, 13, "%s\n", description)

	xhash := xstrings.Or(hash, "(no hash)")
	Hprintf("Hash:", 1, 13, "%s (SHA1)\n", xhash)

	Hprintf("Installed:", 1, 13, "%s\n", xstrings.Ternary(installed, "YES", "NO"))

	xlocations := xslices.Ensure(locations, "(no valid locations)")
	HprintSlice("Locations:", 1, 13, xlocations, 1)

	Hprintf("Tracked:", 1, 13, "%s\n", xstrings.Ternary(tracked, "YES", "NO"))

	version := xstrings.Or(metadata.Version, "(no version)")
	Hprintf("Version:", 1, 13, "%s\n", version)
}
