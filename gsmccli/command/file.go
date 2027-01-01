package command

import (
	"context"
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/gsmccli/auxiliary"
	"github.com/dmmdgm/gsmc-pack/gsmccli/output"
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
			args, retries := cmd.StringArgs("files"), cmd.Int("retries")

			mcdir, pfpath := cmd.String("mcdir"), cmd.String("packfile")
			if !filepath.IsAbs(pfpath) {
				pfpath = filepath.Join(mcdir, pfpath)
			}

			packfile, err := gsmclib.ReadPackfile(pfpath)
			if err != nil {
				return err
			}

		FileLoop:
			for index, arg := range args {
				for _, registry := range auxiliary.Registries {
					if hash, pkg, err := registry.File(arg, retries); err == nil {
						output.Index(arg, index, len(args), func() { output.Package(hash, pkg, packfile) })
						continue FileLoop
					}
				}

				output.Index(arg, index, len(args), func() { output.Error("No compatible results.") })
			}

			return nil
		},
	}
}
