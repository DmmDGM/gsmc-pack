package gsmccli

import (
	"fmt"
	"math"
	"strings"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
)

func Confirmf(format string, args ...any) bool {
	fmt.Printf(fmt.Sprintf("%s [y/N] ", format), args...)

	var confirmation string
	fmt.Scanln(&confirmation)
	switch strings.ToUpper(confirmation) {
	case "Y", "YES", "T", "TRUE", "1":
		return true
	default:
		return false
	}
}

func Hprintf(header string, indent, padding int, format string, args ...any) {
	prefix := strings.Repeat(" ", indent*4)
	postfix := strings.Repeat(" ", padding-len(header))
	fmt.Print(prefix + header + postfix)

	fmt.Printf(format, args...)
}

func Hprints[T comparable](header string, indent, padding int, slice []T, wrap int, target T) {
	for index, value := range slice {
		if index == 0 {
			Hprintf(header, indent, padding, "")
		} else if index%wrap == 0 {
			Hprintf("", indent, padding, "")
		}

		fmt.Print(value)
		if value == target {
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

func PrintMissingPackage(title string, index, total int) {
	padding := 1 + int(math.Log10(float64(total)))
	Hprintf("", 0, 0, "[%*d/%d] %s\n", padding, index+1, total, title)
	fmt.Print("\n")

	Hprintf("", 1, 0, "Error: No compatible results.\n")

	fmt.Print("\n")
}

func PrintPackage(title string, index, total int, hash string, pkg gsmclib.Package, environment gsmclib.MonoEnvironment) {
	var loaderCompatibility string
	isLoaderCompatible := environment.IsCompatibleWithLoaders(pkg.Environment.Loaders)
	if isLoaderCompatible {
		loaderCompatibility = "OK"
	} else {
		loaderCompatibility = "ERR"
	}
	compatibleLoader := environment.WhichCompatibleLoader(pkg.Environment.Loaders)

	var mcversionCompatibility string
	isMCVersionCompatible := environment.IsCompatibleWithMCVersions(pkg.Environment.MCVersions)
	if isMCVersionCompatible {
		mcversionCompatibility = "OK"
	} else {
		mcversionCompatibility = "ERR"
	}
	compatibleMCVersion := environment.WhichCompatibleMCVersion(pkg.Environment.MCVersions)

	var shaderCompatibility string
	isShaderCompatible := environment.IsCompatibleWithShaders(pkg.Environment.Shaders)
	if isShaderCompatible {
		shaderCompatibility = "OK"
	} else {
		shaderCompatibility = "ERR"
	}
	compatibleShader := environment.WhichCompatibleShader(pkg.Environment.Shaders)
	fmt.Println(pkg, environment, compatibleShader)

	var environmentCompatibility string
	isEnvironmentCompatible := isLoaderCompatible && isMCVersionCompatible && isShaderCompatible
	if isEnvironmentCompatible {
		environmentCompatibility = "COMPATIBLE"
	} else {
		environmentCompatibility = "INCOMPATIBLE"
	}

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
