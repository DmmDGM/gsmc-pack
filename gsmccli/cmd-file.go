package gsmccli

import (
	"context"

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
			mcdir, filename := cmd.String("mcdir"), cmd.String("packfile")
			packfilepath := JoinPackfileSrcpath(mcdir, filename)
			packfile, err := gsmclib.ReadPackfile(packfilepath)
			if err != nil {
				return err
			}

			retries := cmd.Int("retries")

			files := cmd.StringArgs("files")
			total := len(files)

		FileLoop:
			for index, file := range files {
				for _, registry := range Registries {
					hash, pkg, err := registry.FetchPackageFromFile(file, retries)
					if err == nil {
						PrintPackage(file, index, total, hash, pkg, packfile.Environment)
						continue FileLoop
					}
				}

				PrintMissingPackage(file, index, total)
			}

			return nil
		},
	}
}
