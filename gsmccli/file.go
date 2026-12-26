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
			retries := cmd.Int("retries")

			files := cmd.StringArgs("files")
			total := len(files)

			dirpath, filename := cmd.String("mcdir"), cmd.String("packfile")
			srcpath := JoinPackfileSrcpath(dirpath, filename)
			packfile, err := gsmclib.ReadPackfile(srcpath)
			if err != nil {
				return err
			}

		FileLoop:
			for index, file := range files {
				for _, registry := range Registries {
					hash, pkg, err := registry.FetchPackageFromFile(file, retries)
					if err == nil {
						PrintTitledPackage(file, index, total, hash, pkg, packfile.Environment)
						continue FileLoop
					}
				}

				PrintTitledMissingPackage(file, index, total)
			}

			return nil
		},
	}
}
