package commands

import (
	"context"

	"github.com/dmmdgm/gsmc-pack/gsmccli/internal"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility"
	"github.com/urfave/cli/v3"
)

func FileCommand() *cli.Command {
	return &cli.Command{
		Name:  "file",
		Usage: "Finds a package in online registries from an existing package file",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:        "api",
				Aliases:     []string{"A"},
				Value:       string(gsmclib.UnknownAPI),
				Usage:       "api override",
				HideDefault: true,
			},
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
			mcdir, packfilename := cmd.String("mcdir"), cmd.String("packfile")
			packfilepath := utility.JoinFilepaths(mcdir, packfilename)
			packfile, err := gsmclib.ReadPackfile(packfilepath)
			if err != nil {
				return err
			}

			files := cmd.StringArgs("files")
			total := len(files)

			retries := cmd.Int("retries")
			overrideAPI := gsmclib.CoerceAPI(cmd.String("api"))
			registries := internal.PickRegistries([]gsmclib.API{overrideAPI.Or(gsmclib.AnyAPI)})

		FileLoop:
			for index, file := range files {
				for _, registry := range registries {
					if hash, pkg, err := registry.FetchPackageFromFile(file, retries); err == nil {
						internal.Xprint(file, index, total,
							func() { internal.XxprintPackage(hash, pkg, packfile.Environment) },
						)
						continue FileLoop
					}
				}

				internal.Xprint(file, index, total,
					func() { internal.XxprintError("No compatible results.") },
				)
			}

			return nil
		},
	}
}
