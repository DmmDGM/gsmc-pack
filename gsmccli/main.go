package gsmccli

import (
	"fmt"
	"log"
	"math"
	"os"
	"path"
	"strings"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/modrinth"
	"github.com/urfave/cli/v3"
)

var (
	Registries map[gsmclib.API]gsmclib.Registry = map[gsmclib.API]gsmclib.Registry{
		gsmclib.ModrinthAPI: modrinth.ModrinthRegistry{},
	}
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
	Hprinth(header, indent, padding)

	fmt.Printf(format, args...)
}

func Hprinth(header string, indent, padding int) {
	prefix := strings.Repeat(" ", indent*4)
	postfix := strings.Repeat(" ", padding-len(header))

	fmt.Print(prefix + header + postfix)
}

func Hprintsw[T comparable](header string, indent, padding int, slice []T, wrap int) {
	for index, value := range slice {
		if index == 0 {
			Hprinth(header, indent, padding)
		} else if index%wrap == 0 {
			Hprinth("", indent, padding)
		}

		fmt.Print(value)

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

func Hprintswt[T comparable](header string, indent, padding int, slice []T, wrap int, target T) {
	for index, value := range slice {
		if index == 0 {
			Hprinth(header, indent, padding)
		} else if index%wrap == 0 {
			Hprinth("", indent, padding)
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

func JoinPackfileSrcpath(dirpath string, filename string) string {
	if path.IsAbs(filename) {
		return filename
	} else {
		return path.Join(dirpath, filename)
	}
}

func New() *cli.Command {
	dirpath, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	return &cli.Command{
		Name:    "gsmc-pack",
		Usage:   ":3",
		Version: gsmclib.BuildVersion,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "mcdir",
				Aliases: []string{"m"},
				Value:   dirpath,
				Usage:   "Minecraft directory",
			},
			&cli.StringFlag{
				Name:    "packfile",
				Aliases: []string{"p"},
				Value:   gsmclib.DefaultPackfileFilename,
				Usage:   "packfile filepath",
			},
		},
		Commands: []*cli.Command{
			InitCommand(),
			SyncCommand(),
			AddCommand(),
			UpdateCommand(),
			TestCommand(),
			RemoveCommand(),
			StatCommand(),
			ListCommand(),
			InfoCommand(),
			FileCommand(),
			SearchCommand(),
			TrackCommand(),
			TrackallCommand(),
			MigrateCommand(),
			CacheCommand(),
		},
		UseShortOptionHandling: true,
	}
}

func PrintTitledPackage(title string, index, total int, hash string, pkg gsmclib.Package, environment gsmclib.MonoEnvironment) {
	var environmentCompatibility string
	if environment.IsCompatibleWithPolyEnvironment(pkg.Environment) {
		environmentCompatibility = "COMPATIBLE"
	} else {
		environmentCompatibility = "INCOMPATIBLE"
	}

	var loaderCompatibility string
	if environment.IsCompatibleWithLoaders(pkg.Environment.Loaders) {
		loaderCompatibility = "OK"
	} else {
		loaderCompatibility = "ERR"
	}
	compatibleLoader := environment.WhichCompatibleLoader(pkg.Environment.Loaders)

	var shaderCompatibility string
	if environment.IsCompatibleWithShaders(pkg.Environment.Shaders) {
		shaderCompatibility = "OK"
	} else {
		shaderCompatibility = "ERR"
	}
	compatibleShader := environment.WhichCompatibleShader(pkg.Environment.Shaders)

	var versionCompatibility string
	if environment.IsCompatibleWithVersions(pkg.Environment.Versions) {
		versionCompatibility = "OK"
	} else {
		versionCompatibility = "ERR"
	}
	compatibleVersion := environment.WhichCompatibleVersion(pkg.Environment.Versions)

	padding := 1 + int(math.Log10(float64(total)))
	Hprintf("", 0, 0, "[%*d/%d] %s\n", padding, index+1, total, title)
	fmt.Print("\n")

	Hprintf("Hash:", 1, 13, "%s (SHA1)\n", hash)

	Hprintf("Upstream:", 1, 13, "%s (%s@%s)\n", pkg.Upstream.API, pkg.Upstream.ID, pkg.Upstream.Tag)
	Hprintf("", 1, 13, "%s\n", pkg.Upstream.URL)

	Hprintf("Environment:", 1, 13, "%s (running %s got %s [%s] | running %s got %s [%s] | running %s got %s [%s])\n",
		environmentCompatibility,
		environment.Loader, compatibleLoader, loaderCompatibility,
		environment.Shader, compatibleShader, shaderCompatibility,
		environment.Version, compatibleVersion, versionCompatibility,
	)

	if len(pkg.Environment.Loaders) > 0 {
		Hprintswt("Supports:", 1, 13, pkg.Environment.Loaders, 10, compatibleLoader)
	} else {
		Hprintf("Supports:", 1, 13, "%s*\n", gsmclib.NoLoader)
	}

	if len(pkg.Environment.Shaders) > 0 {
		Hprintswt("", 1, 13, pkg.Environment.Shaders, 10, compatibleShader)
	} else {
		Hprintf("", 1, 13, "%s*\n", gsmclib.NoShader)
	}

	if len(pkg.Environment.Versions) > 0 {
		Hprintswt("", 1, 13, pkg.Environment.Versions, 10, compatibleVersion)
	} else {
		Hprintf("", 1, 13, "%s*\n", gsmclib.LatestMinecraftVersion)
	}

	Hprintsw("Types:", 1, 13, pkg.Types, 10)

	fmt.Print("\n")
}

func PrintTitledMissingPackage(title string, index, total int) {
	padding := 1 + int(math.Log10(float64(total)))
	Hprintf("", 0, 0, "[%*d/%d] %s\n", padding, index+1, total, title)
	fmt.Print("\n")

	Hprintf("", 1, 0, "Error: Not Found\n")

	fmt.Print("\n")
}
