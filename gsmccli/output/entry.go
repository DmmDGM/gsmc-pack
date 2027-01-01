package output

import (
	"path"
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/gsmccli/auxiliary"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
	"github.com/dmmdgm/gsmc-pack/utility/xstrings"
)

func Entry(hash string, entry auxiliary.Entry) {
	var name, id string
	if entry.Metadata != nil {
		name, id = entry.Metadata.Name, xstrings.Or(entry.Metadata.ID, "n/a")
		if name == "" {
			name = xstrings.Or(filepath.Base(entry.Filepath), "N/A")
		}
	} else if entry.Package != nil {
		name, id = xstrings.Or(path.Base(entry.Package.Upstream.URL), "N/A"), "n/a"
	} else {
		name, id = "N/A", "n/a"
	}

	Line("Name:", 1, 11, "%s [%s]\n", name, id)

	Line("Hash:", 1, 11, "%s (SHA1)\n", hash)

	Line("Installed:", 1, 11, "%s\n", xstrings.Ternary(entry.Installed, "YES", "NO"))

	locations := xslices.Ensure(entry.Locations, "(no file)")

	Slice("Locations:", 1, 11, locations, 1)

	Line("Tracked:", 1, 11, "%s\n", xstrings.Ternary(entry.Package != nil, "YES", "NO"))

	var url string
	if entry.Package != nil {
		url = xstrings.Or(entry.Package.Upstream.URL, "(no url)")
	} else {
		url = "(no url)"
	}

	Line("Upstream:", 1, 11, "%s\n", url)
}
