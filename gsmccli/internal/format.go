package internal

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/metadata"
	"github.com/dmmdgm/gsmc-pack/utility"
)

func AskfYes(format string, args ...any) bool {
	fmt.Printf(fmt.Sprintf("%s [y/N] ", format), args...)

	var confirmation string
	switch fmt.Scanln(&confirmation); strings.ToUpper(confirmation) {
	case "Y", "YES":
		return true
	default:
		return false
	}
}

func HprintSlice[T ~string](header string, indent, margin int, slice []T, wrap int, specials ...T) {
	Hprintf(header, indent, margin, "")

	for index, value := range slice {
		if index > 0 && index%wrap == 0 {
			Hprintf("", indent, margin, "")
		}

		fmt.Print(value)

		if slices.Contains(specials, value) {
			fmt.Print("*")
		}

		if index == len(slice)-1 {
			fmt.Print("\n")
		} else if index%wrap == wrap-1 {
			fmt.Print(",\n")
		} else {
			fmt.Print(", ")
		}
	}

	if len(slice) == 0 {
		fmt.Print("\n")
	}
}

func Hprintf(header string, indent, margin int, format string, args ...any) {
	fmt.Print(strings.Repeat(" ", indent*4) + header + strings.Repeat(" ", margin-len(header)))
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

func XxprintEntry(entry Entry) {
	if entry.Exists {
		Hprintf("Name (ID):", 1, 11, "%s (%s)\n", entry.Name, entry.ID)

		HprintSlice("Locations:", 1, 11, entry.Locations, 1)
	}

	if entry.Tracked {
		Hprintf("Upstream:", 1, 11, "%s\n", entry.Upstream)

		HprintSlice("Types:", 1, 11, entry.Types, 10)
	}

	existsStatus := utility.Ternary(entry.Exists, "YES", "NO")

	Hprintf("Exists:", 1, 11, "%s\n", existsStatus)

	trackedStatus := utility.Ternary(entry.Tracked, "YES", "NO")

	Hprintf("Tracked:", 1, 11, "%s\n", trackedStatus)

	if entry.Tracked {
		installedStatus := utility.Ternary(entry.Installed, "YES", "NO")
		Hprintf("Installed:", 1, 11, "%s\n", installedStatus)
	}
}

func XxprintError(err string) {
	Hprintf("Error:", 1, 7, "%s\n", err)
}

func XxprintMetadata(hash string, metadata metadata.Metadata, tracked bool, locations []string) {
	Hprintf("Name (ID):", 1, 13, "%s (%s)\n", metadata.Name, metadata.ID)

	Hprintf("Hash:", 1, 13, "%s (SHA1)\n", hash)

	HprintSlice("Authors:", 1, 13, metadata.Authors, 10)

	Hprintf("Description:", 1, 13, "%s\n", metadata.Description)

	Hprintf("Version:", 1, 13, "%s\n", metadata.Version)

	HprintSlice("Locations:", 1, 13, locations, 1)

	trackedStatus := utility.Ternary(tracked, "YES", "NO")

	Hprintf("Tracked:", 1, 13, "%s\n", trackedStatus)
}

func XxprintPackage(hash string, pkg gsmclib.Package, environment gsmclib.MonoEnvironment) {
	Hprintf("Hash:", 1, 13, "%s (SHA1)\n", hash)

	Hprintf("Upstream:", 1, 13, "%s (%s@%s)\n", pkg.Upstream.API, pkg.Upstream.ID, pkg.Upstream.Tag)
	Hprintf("", 1, 13, "%s\n", pkg.Upstream.URL)

	isLoaderCompatible := environment.IsCompatibleWithLoaders(pkg.Environment.Loaders)
	loaderCompatibility := utility.Ternary(isLoaderCompatible, "OK", "ERR")
	compatibleLoader := environment.WhichCompatibleLoader(pkg.Environment.Loaders)

	isMCVersionCompatible := environment.IsCompatibleWithMCVersions(pkg.Environment.MCVersions)
	mcversionCompatibility := utility.Ternary(isMCVersionCompatible, "OK", "ERR")
	compatibleMCVersion := environment.WhichCompatibleMCVersion(pkg.Environment.MCVersions)

	isShaderCompatible := environment.IsCompatibleWithShaders(pkg.Environment.Shaders)
	shaderCompatibility := utility.Ternary(isShaderCompatible, "OK", "ERR")
	compatibleShader := environment.WhichCompatibleShader(pkg.Environment.Shaders)

	isEnvironmentCompatible := isLoaderCompatible && isMCVersionCompatible && isShaderCompatible
	environmentCompatibility := utility.Ternary(isEnvironmentCompatible, "COMPATIBLE", "INCOMPATIBLE")

	Hprintf("Environment:", 1, 13, "%s (running %s got %s [%s] | running %s got %s [%s] | running %s got %s [%s])\n",
		environmentCompatibility,
		environment.Loader, compatibleLoader, loaderCompatibility,
		environment.MCVersion, compatibleMCVersion, mcversionCompatibility,
		environment.Shader, compatibleShader, shaderCompatibility,
	)

	if len(pkg.Environment.Loaders) > 0 {
		HprintSlice("Supports:", 1, 13, pkg.Environment.Loaders, 10, compatibleLoader)
	} else {
		Hprintf("Supports:", 1, 13, "%s*\n", gsmclib.NoLoader)
	}

	if len(pkg.Environment.Shaders) > 0 {
		HprintSlice("", 1, 13, pkg.Environment.Shaders, 10, compatibleShader)
	} else {
		Hprintf("", 1, 13, "%s*\n", gsmclib.NoShader)
	}

	if len(pkg.Environment.MCVersions) > 0 {
		HprintSlice("", 1, 13, pkg.Environment.MCVersions, 10, compatibleMCVersion)
	} else {
		Hprintf("", 1, 13, "%s*\n", gsmclib.LatestMCVersion)
	}

	HprintSlice("Types:", 1, 13, pkg.Types, 10, gsmclib.UnknownType)
}
