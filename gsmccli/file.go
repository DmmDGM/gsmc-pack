package gsmccli

import (
	"context"
	"fmt"
	"math"
	"path"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/urfave/cli/v3"
)

func FileCommand() *cli.Command {
	return &cli.Command{
		Name:  "file",
		Usage: "Finds a package in online registries from an existing package file",
		Arguments: []cli.Argument{
			&cli.StringArgs{
				Name: "files",
				Min:  1,
				Max:  -1,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			retries := cmd.Int("retries")

			files := cmd.StringArgs("files")
			total := len(files)
			width := 1 + int(math.Log10(float64(total)))

			dirpath, filename := cmd.String("mcdir"), cmd.String("packfile")
			var srcpath string
			if path.IsAbs(filename) {
				srcpath = filename
			} else {
				srcpath = path.Join(dirpath, filename)
			}

			packfile, err := gsmclib.ReadPackfile(srcpath)
			if err != nil {
				return err
			}

		FileLoop:
			for index, file := range files {
				for _, registry := range Registries {
					hash, pkg, err := registry.FetchPackageFromFile(file, retries)
					if err != nil {
						continue
					}

					var environmentCompatibility string
					if packfile.Environment.IsCompatibleWithPolyEnvironment(pkg.Environment) {
						environmentCompatibility = "COMPATIBLE"
					} else {
						environmentCompatibility = "INCOMPATIBLE"
					}

					var loaderCompatibility string
					if packfile.Environment.IsCompatibleWithLoaders(pkg.Environment.Loaders) {
						loaderCompatibility = "OK"
					} else {
						loaderCompatibility = "ERR"
					}
					compatibleLoader := packfile.Environment.WhichCompatibleLoader(pkg.Environment.Loaders)

					var shaderCompatibility string
					if packfile.Environment.IsCompatibleWithShaders(pkg.Environment.Shaders) {
						shaderCompatibility = "OK"
					} else {
						shaderCompatibility = "ERR"
					}
					compatibleShader := packfile.Environment.WhichCompatibleShader(pkg.Environment.Shaders)

					var versionCompatibility string
					if packfile.Environment.IsCompatibleWithVersions(pkg.Environment.Versions) {
						versionCompatibility = "OK"
					} else {
						versionCompatibility = "ERR"
					}
					compatibleVersion := packfile.Environment.WhichCompatibleVersion(pkg.Environment.Versions)

					Hprintf("", 0, 0, "[%*d/%d] %s\n", width, index+1, total, file)
					fmt.Print("\n")

					Hprintf("Hash:", 1, 13, "%s (SHA1)\n", hash)

					Hprintf("Upstream:", 1, 13, "%s (%s@%s)\n", pkg.Upstream.API, pkg.Upstream.ID, pkg.Upstream.Tag)
					Hprintf("", 1, 13, "%s\n", pkg.Upstream.URL)

					Hprintf("Environment:", 1, 13, "%s (running %s got %s [%s] | running %s got %s [%s] | running %s got %s [%s])\n",
						environmentCompatibility,
						packfile.Environment.Loader, compatibleLoader, loaderCompatibility,
						packfile.Environment.Shader, compatibleShader, shaderCompatibility,
						packfile.Environment.Version, compatibleVersion, versionCompatibility,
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

					continue FileLoop
				}

				Hprintf("", 0, 0, "[%*d/%d] %s\n", width, index+1, total, file)
				fmt.Print("\n")

				Hprintf("", 1, 0, "Error: Not Found\n")

				fmt.Print("\n")
			}

			return nil
		},
	}
}
