package internal

import (
	"fmt"
	"math"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/metadata"
	"github.com/dmmdgm/gsmc-pack/utility"
)

func Xprint(
	title string, index, total int,
	xxprints ...func(),
) {
	Hprintf("", 0, 0, "[%*d/%d] %s\n", 1+int(math.Log10(float64(total))), index+1, total, title)
	fmt.Print("\n")

	for _, xxprint := range xxprints {
		xxprint()
		fmt.Print("\n")
	}
}

func XxprintError(err string) {
	indent, margin := 1, 7

	Hprintf("Error:", indent, margin, "%s\n", err)
}

func XxprintMetadata(
	hash string,
	metadata metadata.Metadata,
	tracked bool, locations []string, installations []string,
) {
	indent, margin, onewrap := 1, utility.Ternary(tracked, 15, 13), 1

	Hprintf("Name (ID):", indent, margin, "%s (%s)\n", metadata.Name, metadata.ID)

	Hprintf("Hash:", indent, margin, "%s (SHA1)\n", hash)

	HprintSlice("Authors:", indent, margin, metadata.Authors, 10)

	Hprintf("Description:", indent, margin, "%s\n", metadata.Description)

	Hprintf("Version:", indent, margin, "%s\n", metadata.Version)

	trackedStatus := utility.Ternary(tracked, "YES", "NO")

	Hprintf("Tracked:", indent, margin, "%s\n", trackedStatus)

	HprintSlice("Locations:", indent, margin, locations, onewrap)

	if tracked {
		HprintSlice("Installations:", indent, margin, installations, onewrap)
	}
}

func XxprintPackage(
	hash string, pkg gsmclib.Package,
	environment gsmclib.MonoEnvironment,
) {
	indent, margin, longwrap := 1, 13, 10

	Hprintf("Hash:", indent, margin, "%s (SHA1)\n", hash)

	Hprintf("Upstream:", indent, margin, "%s (%s@%s)\n", pkg.Upstream.API, pkg.Upstream.ID, pkg.Upstream.Tag)
	Hprintf("", indent, margin, "%s\n", pkg.Upstream.URL)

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

	Hprintf("Environment:", indent, margin, "%s (running %s got %s [%s] | running %s got %s [%s] | running %s got %s [%s])\n",
		environmentCompatibility,
		environment.Loader, compatibleLoader, loaderCompatibility,
		environment.MCVersion, compatibleMCVersion, mcversionCompatibility,
		environment.Shader, compatibleShader, shaderCompatibility,
	)

	if len(pkg.Environment.Loaders) > 0 {
		HprintSlice("Supports:", indent, margin, pkg.Environment.Loaders, longwrap, compatibleLoader)
	} else {
		Hprintf("Supports:", indent, margin, "%s*\n", gsmclib.NoLoader)
	}

	if len(pkg.Environment.Shaders) > 0 {
		HprintSlice("", indent, margin, pkg.Environment.Shaders, longwrap, compatibleShader)
	} else {
		Hprintf("", indent, margin, "%s*\n", gsmclib.NoShader)
	}

	if len(pkg.Environment.MCVersions) > 0 {
		HprintSlice("", indent, margin, pkg.Environment.MCVersions, longwrap, compatibleMCVersion)
	} else {
		Hprintf("", indent, margin, "%s*\n", gsmclib.LatestMCVersion)
	}

	HprintSlice("Types:", indent, margin, pkg.Types, longwrap, gsmclib.UnknownType)
}
