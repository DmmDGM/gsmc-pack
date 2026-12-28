package gsmccli

import (
	"fmt"
	"math"
	"strings"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/metadata"
	"github.com/dmmdgm/gsmc-pack/utility"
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
	Hprintf(header, indent, padding, "")

	for index, value := range slice {
		if index > 0 && index%wrap == 0 {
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

func PrintInvalidMetadata(title string, index, total int) {
	padding := 1 + int(math.Log10(float64(total)))
	Hprintf("", 0, 0, "[%*d/%d] %s\n", padding, index+1, total, title)

	fmt.Print("\n")

	Hprintf("Error:", 1, 7, " Failed to parse metadata.\n")

	fmt.Print("\n")
}

func PrintValidMetadata(index, total int, hash string, metadata metadata.Metadata, locations []string, installations []string) {
	usageStatus := utility.Ternary(len(locations) > 0, "Within Minecraft Instance", "Outside Minecraft Instance")

	var installationStatus string
	switch true {
	case len(installations) > 0:
		installationStatus = "Installed"
	case len(locations) > 0:
		installationStatus = "Untracked"
	default:
		installationStatus = "Ignored"
	}

	padding := 1 + int(math.Log10(float64(total)))
	Hprintf("", 0, 0, "[%*d/%d] %s (%s)\n", padding, index+1, total, metadata.Name, metadata.ID)

	fmt.Print("\n")

	Hprints("Authors:", 1, 15, metadata.Authors, 10, "")

	Hprintf("Description:", 1, 15, "%s\n", metadata.Description)

	Hprintf("Version:", 1, 15, "%s\n", metadata.Version)

	Hprintf("Hash:", 1, 15, "%s (SHA1)\n", hash)

	Hprintf("Locations:", 1, 15, "%s\n", usageStatus)

	if len(locations) > 0 {
		Hprints("", 1, 15, locations, 1, "")
	}

	Hprintf("Installations:", 1, 15, "%s\n", installationStatus)

	if len(installations) > 0 {
		Hprints("", 1, 15, installations, 1, "")
	}

	fmt.Print("\n")
}
