package command

import (
	"context"
	"maps"
	"path/filepath"
	"slices"

	"github.com/dmmdgm/gsmc-pack/gsmccli/auxiliary"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/urfave/cli/v3"
)

func AddCommand() *cli.Command {
	return &cli.Command{
		Name:  "add",
		Usage: "Adds and installs a new package to the GSMC packfile",
		Arguments: []cli.Argument{
			&cli.StringArgs{
				Name: "queries",
				Min:  1,
				Max:  -1,
			},
		},
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "dry",
				Aliases: []string{"d"},
				Value:   false,
				Usage:   "dry run",
			},
			&cli.IntFlag{
				Name:    "retries",
				Aliases: []string{"r"},
				Value:   5,
				Usage:   "ratelimit retries",
			},
			&cli.BoolFlag{
				Name:    "save",
				Aliases: []string{"s"},
				Value:   false,
				Usage:   "save only",
			},
			&cli.IntFlag{
				Name:    "parallel",
				Aliases: []string{"l"},
				Value:   3,
				Usage:   "parallel downloads",
			},
			&cli.BoolFlag{
				Name:    "write",
				Aliases: []string{"w"},
				Value:   false,
				Usage:   "write only",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			mcdir, srcpath := cmd.String("mcdir"), cmd.String("packfile")
			if !filepath.IsAbs(srcpath) {
				srcpath = filepath.Join(mcdir, srcpath)
			}
			packfile, err := gsmclib.ReadPackfile(srcpath)
			if err != nil {
				return err
			}

			var queue auxiliary.Queue = slices.Collect(maps.Values(packfile.Packages))
			queue.Start(5)
			return nil
		},
	}
}
