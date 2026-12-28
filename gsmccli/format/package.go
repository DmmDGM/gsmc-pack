package format

import (
	"fmt"
	"math"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility"
)

func PrintFoundPackage(title string, index, total int, hash string, pkg gsmclib.Package, environment gsmclib.MonoEnvironment) {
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

	padding := 1 + int(math.Log10(float64(total)))
	Hprintf("", 0, 0, "[%*d/%d] %s\n", padding, index+1, total, title)

	fmt.Print("\n")

	Hprintf("Hash:", 1, 13, "%s (SHA1)\n", hash)

	Hprintf("Upstream:", 1, 13, "%s (%s@%s)\n", pkg.Upstream.API, pkg.Upstream.ID, pkg.Upstream.Tag)
	Hprintf("", 1, 13, "%s\n", pkg.Upstream.URL)

	Hprintf("Environment:", 1, 13, "%s (running %s got %s [%s] | running %s got %s [%s] | running %s got %s [%s])\n",
		environmentCompatibility,
		environment.Loader, compatibleLoader, loaderCompatibility,
		environment.MCVersion, compatibleMCVersion, mcversionCompatibility,
		environment.Shader, compatibleShader, shaderCompatibility,
	)

	if len(pkg.Environment.Loaders) > 0 {
		Hprints("Supports:", 1, 13, pkg.Environment.Loaders, 10, compatibleLoader)
	} else {
		Hprintf("Supports:", 1, 13, "%s*\n", gsmclib.NoLoader)
	}

	if len(pkg.Environment.Shaders) > 0 {
		Hprints("", 1, 13, pkg.Environment.Shaders, 10, compatibleShader)
	} else {
		Hprintf("", 1, 13, "%s*\n", gsmclib.NoShader)
	}

	if len(pkg.Environment.MCVersions) > 0 {
		Hprints("", 1, 13, pkg.Environment.MCVersions, 10, compatibleMCVersion)
	} else {
		Hprintf("", 1, 13, "%s*\n", gsmclib.LatestMCVersion)
	}

	Hprints("Types:", 1, 13, pkg.Types, 10, gsmclib.UnknownType)

	fmt.Print("\n")
}

func PrintMissingPackage(title string, index, total int) {
	padding := 1 + int(math.Log10(float64(total)))
	Hprintf("", 0, 0, "[%*d/%d] %s\n", padding, index+1, total, title)

	fmt.Print("\n")

	Hprintf("Error:", 1, 7, "No compatible results.\n")

	fmt.Print("\n")
}
