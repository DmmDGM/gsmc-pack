package internal

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
	"github.com/dmmdgm/gsmc-pack/utility/xstrings"
)

func AskfYes(format string, args ...any) bool {
	prompt := fmt.Sprintf("%s [y/N] ", format)
	fmt.Printf(prompt, args...)

	var confirmation string
	switch fmt.Scanln(&confirmation); strings.ToUpper(confirmation) {
	case "Y", "YES":
		return true
	default:
		return false
	}
}

func Exitf(format string, args ...any) error {
	fmt.Printf(format, args...)
	return nil
}

func HprintSlice[T ~string](header string, indent, margin int, slice []T, wrap int, specials ...T) {
	Hprintf(header, indent, margin, "")

	for index, value := range slice {
		if index != 0 && index%wrap == 0 {
			Hprintf("", indent, margin, "")
		}

		fmt.Print(value)

		if slices.Contains(specials, value) {
			fmt.Print("*")
		}

		if index != len(slice)-1 {
			fmt.Print(", ")

			if index%wrap == wrap-1 {
				fmt.Print("\n")
			}
		}
	}

	fmt.Print("\n")
}

func Hprintf(header string, indent, margin int, format string, args ...any) {
	fmt.Print(strings.Repeat("    ", indent))
	fmt.Print(header)
	fmt.Print(strings.Repeat(" ", margin-len(header)))

	fmt.Printf(format, args...)
}

func Xprint(title string, index, total int, xxprints ...func()) {
	Hprintf("", 0, 0, "[%*d/%d] %s\n", 1+int(math.Log10(float64(total))), index+1, total, title)
	fmt.Print("\n")

	for _, xxprint := range xxprints {
		xxprint()
		fmt.Print("\n")
	}
}

func XprintStat(mcdir, packfilepath string, packfile gsmclib.Packfile, instance gsmclib.Instance, entries Entries) {
	Hprintf("", 0, 0, "Packfile\n")
	fmt.Print("\n")

	XxprintPackfile(packfilepath, packfile)

	fmt.Print("\n")

	Hprintf("Instance:", 0, 10, "\n")

	fmt.Print("\n")
}

func XxprintEntry(entry Entry) {
	if entry.Metadata != nil {
		if name, id := entry.Metadata.Name, xstrings.Or(entry.Metadata.ID, "n/a"); name != "" {
			Hprintf("Name (ID):", 1, 15, "%s (%s)\n", name, id)
		} else if len(entry.Locations) > 0 {
			Hprintf("Name (ID):", 1, 15, "%s (%s)\n", filepath.Base(entry.Locations[0]), id)
		} else {
			Hprintf("Name (ID):", 1, 15, "%s (%s)\n", "N/A", id)
		}
	}

	if len(entry.Locations) > 0 {
		Hprintf("File Found:", 1, 15, "%s\n", "YES")

		HprintSlice("Locations:", 2, 11, entry.Locations, 1)
	} else {
		Hprintf("File Found:", 1, 15, "%s\n", "NO")
	}

	if entry.Package != nil {
		Hprintf("Tracked:", 1, 15, "%s\n", "YES")

		Hprintf("Upstream:", 2, 11, "%s\n", entry.Package.Upstream.URL)

		Hprintf("Installed:", 2, 11, "%s\n", xstrings.Ternary(entry.Installed, "YES", "NO"))
	} else {
		Hprintf("Tracked:", 1, 15, "%s\n", "NO")
	}
}

func XxprintError(err string) {
	Hprintf("Error:", 1, 7, "%s\n", err)
}

func XxprintMetadata(hash string, tracked bool, metadata metadata.Metadata, file string, locations []string) {
	if name, id := metadata.Name, xstrings.Or(metadata.ID, "n/a"); name != "" {
		Hprintf("Name (ID):", 1, 13, "%s (%s)\n", name, id)
	} else {
		Hprintf("Name (ID):", 1, 13, "%s (%s)\n", filepath.Base(file), id)
	}

	HprintSlice("Authors:", 1, 13, metadata.Authors, 10)

	Hprintf("Description:", 1, 13, "%s\n", metadata.Description)

	Hprintf("Hash:", 1, 13, "%s (SHA1)\n", hash)

	HprintSlice("Locations:", 1, 13, locations, 1)

	Hprintf("Tracked:", 1, 13, "%s\n", xstrings.Ternary(tracked, "YES", "NO"))

	Hprintf("Version:", 1, 13, "%s\n", metadata.Version)
}

func XxprintPackage(hash string, pkg gsmclib.Package, environment gsmclib.MonoEnvironment) {
	loader := environment.Loader.Which(xslices.Ensure(pkg.Environment.Loaders, gsmclib.AnyLoader))
	mcversion := environment.MCVersion.Which(xslices.Ensure(pkg.Environment.MCVersions, gsmclib.AnyMCVersion))
	shader := environment.Shader.Which(xslices.Ensure(pkg.Environment.Shaders, gsmclib.AnyShader))

	fallbackLoader := xstrings.Ternary(len(pkg.Environment.Loaders) > 0, pkg.Environment.Loaders[0], gsmclib.NoLoader)
	fallbackMCVersion := xstrings.Ternary(len(pkg.Environment.MCVersions) > 0, pkg.Environment.MCVersions[0], gsmclib.LatestMCVersion)
	fallbackShader := xstrings.Ternary(len(pkg.Environment.Shaders) > 0, pkg.Environment.Shaders[0], gsmclib.NoShader)

	isLoaderCompatible := loader != gsmclib.UnknownLoader
	isMCVersionCompatible := mcversion != gsmclib.UnknownMCVersion
	isShaderCompatible := shader != gsmclib.UnknownShader
	isEnvironmentCompatible := isLoaderCompatible && isMCVersionCompatible && isShaderCompatible

	Hprintf("Compatibility:", 1, 15, "%s\n", xstrings.Ternary(isEnvironmentCompatible, "COMPATIBLE", "INCOMPATIBLE"))

	Hprintf("Environment:", 1, 15, "running %s got %s (loader) [%s]\n", environment.Loader, loader.Or(fallbackLoader), xstrings.Ternary(isLoaderCompatible, "OK", "ERR"))
	Hprintf("", 1, 15, "running %s got %s (shader) [%s]\n", environment.Shader, shader.Or(fallbackShader), xstrings.Ternary(isShaderCompatible, "OK", "ERR"))
	Hprintf("", 1, 15, "running %s got %s (mcversion) [%s]\n", environment.MCVersion, mcversion.Or(fallbackMCVersion), xstrings.Ternary(isMCVersionCompatible, "OK", "ERR"))

	Hprintf("Hash:", 1, 15, "%s (SHA1)\n", hash)

	HprintSlice("Supports:", 1, 15, pkg.Environment.Loaders, 10, loader)
	HprintSlice("", 1, 15, pkg.Environment.Shaders, 10, shader)
	HprintSlice("", 1, 15, pkg.Environment.MCVersions, 10, mcversion)

	HprintSlice("Types:", 1, 15, pkg.Types, 10)

	Hprintf("Upstream:", 1, 15, "%s (%s@%s)\n", pkg.Upstream.API, pkg.Upstream.ID, pkg.Upstream.Tag)
	Hprintf("", 1, 15, "%s\n", pkg.Upstream.URL)
}

func XxprintPackfile(packfilepath string, packfile gsmclib.Packfile) {
	Hprintf("Name (ID):", 1, 13, "%s (%s)\n",
		xstrings.Or(packfile.Name, filepath.Base(packfilepath)),
		xstrings.Or(packfile.ID, "n/a"),
	)

	HprintSlice("Authors:", 1, 13, packfile.Authors, 10)

	Hprintf("Description:", 1, 13, "%s\n", packfile.Description)

	Hprintf("Environment:", 1, 13, "running %s (loader)\n", packfile.Environment.Loader)
	Hprintf("", 1, 13, "running %s (shader)\n", packfile.Environment.Shader)
	Hprintf("", 1, 13, "running %s (mcversion)\n", packfile.Environment.MCVersion)

	Hprintf("Location:", 1, 13, "%s\n", packfilepath)

	Hprintf("Packages:", 1, 13, "%d\n", len(packfile.Packages))

	Hprintf("Version:", 1, 13, "%s\n", packfile.Version)
}
