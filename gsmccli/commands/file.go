package commands

import (
	"context"
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/gsmccli/internal"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/urfave/cli/v3"
)

func FileCommand() *cli.Command {
	return &cli.Command{
		Name:  "file",
		Usage: "Finds a package in online registries from an existing package file",
		Flags: []cli.Flag{
			&cli.IntFlag{
				Name:    "retries",
				Aliases: []string{"r"},
				Value:   5,
				Usage:   "ratelimit retries",
			},
		},
		Arguments: []cli.Argument{
			&cli.StringArgs{
				Name: "files",
				Min:  1,
				Max:  -1,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			files, retries := cmd.StringArgs("files"), cmd.Int("retries")

			mcdir, srcpath := cmd.String("mcdir"), cmd.String("packfile")
			if !filepath.IsAbs(srcpath) {
				srcpath = filepath.Join(mcdir, srcpath)
			}
			packfile, err := gsmclib.ReadPackfile(srcpath)
			if err != nil {
				return err
			}

		FileLoop:
			for index, file := range files {
				for _, registry := range internal.Registries {
					if hash, pkg, err := registry.File(file, retries); err == nil {
						internal.XprintIndexed(file, index, len(files),
							func() { internal.XxprintPackage(hash, pkg, packfile) },
						)
						continue FileLoop
					}
				}

				internal.XprintIndexed(file, index, len(files),
					func() { internal.XxprintError("No compatible results.") },
				)
			}

			return nil
		},
	}
}
