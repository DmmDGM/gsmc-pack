package internal

import (
	"path"
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/utility/xslices"
	"github.com/dmmdgm/gsmc-pack/utility/xstrings"
)

func XxprintEntry(hash string, entry Entry) {
	name, id := "", ""
	switch true {
	case entry.Metadata != nil:
		name, id = entry.Metadata.Name, xstrings.Or(entry.Metadata.ID, "n/a")
		if name == "" {
			name = xstrings.Or(filepath.Base(entry.Srcpath), "N/A")
		}
	case entry.Package != nil:
		name, id = xstrings.Or(path.Base(entry.Package.Upstream.URL), "N/A"), "n/a"
	default:
		name, id = "N/A", "n/a"
	}
	Hprintf("Name:", 1, 11, "%s <%s>\n", name, id)

	xhash := xstrings.Or(hash, "(no hash)")
	Hprintf("Hash:", 1, 11, "%s (SHA1)\n", xhash)

	Hprintf("Installed:", 1, 11, "%s\n", xstrings.Ternary(entry.Installed, "YES", "NO"))

	locations := xslices.Ensure(entry.Locations, "(file not found)")
	HprintSlice("Locations:", 1, 11, locations, 1)

	Hprintf("Tracked:", 1, 11, "%s\n", xstrings.Ternary(entry.Package != nil, "YES", "NO"))

	url := ""
	if entry.Package != nil {
		url = xstrings.Or(entry.Package.Upstream.URL, "(no url)")
	} else {
		url = "(no url)"
	}
	Hprintf("Upstream:", 1, 11, "%s\n", url)
}
