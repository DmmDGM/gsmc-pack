package command

import (
	"context"
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/gsmccli/auxiliary"
	"github.com/dmmdgm/gsmc-pack/gsmccli/output"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility/xstrings"
	"github.com/urfave/cli/v3"
)

func SearchCommand() *cli.Command {
	return &cli.Command{
		Name:  "search",
		Usage: "Finds a package in online registries from a search query",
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
				Name: "queries",
				Min:  1,
				Max:  -1,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			args, retries := cmd.StringArgs("queries"), cmd.Int("retries")

			mcdir, pfpath := cmd.String("mcdir"), cmd.String("packfile")
			if !filepath.IsAbs(pfpath) {
				pfpath = filepath.Join(mcdir, pfpath)
			}

			packfile, err := gsmclib.ReadPackfile(pfpath)
			if err != nil {
				return err
			}

		QueryLoop:
			for index, arg := range args {
				switch api, id, tag, environment := auxiliary.Query(arg); true {
				case tag != nil:
					for _, registry := range auxiliary.Registry(api) {
						if hash, pkg, err := registry.IDTag(id, *tag, retries); err == nil {
							output.Index(arg, index, len(args), func() { output.Package(hash, pkg, packfile) })
							continue QueryLoop
						}

						if hash, pkg, err := registry.SlugTag(id, *tag, retries); err == nil {
							output.Index(arg, index, len(args), func() { output.Package(hash, pkg, packfile) })
							continue QueryLoop
						}
					}
				case environment != nil:
					override := gsmclib.MonoEnvironment{
						Loader:    xstrings.Or(environment.Loader, packfile.Environment.Loader),
						MCVersion: xstrings.Or(environment.MCVersion, packfile.Environment.MCVersion),
						Shader:    xstrings.Or(environment.Shader, packfile.Environment.Shader),
					}

					for _, registry := range auxiliary.Registry(api) {
						hashes, pkgs, err := registry.IDEnvironment(id, override, retries)
						if err == nil && len(hashes) > 0 {
							output.Index(arg, index, len(args), func() { output.Package(hashes[0], pkgs[hashes[0]], packfile) })
							continue QueryLoop
						}

						hashes, pkgs, err = registry.SlugEnvironment(id, override, retries)
						if err == nil && len(hashes) > 0 {
							output.Index(arg, index, len(args), func() { output.Package(hashes[0], pkgs[hashes[0]], packfile) })
							continue QueryLoop
						}
					}
				}

				output.Index(arg, index, len(args), func() { output.Error("No compatible results.") })
			}

			return nil
		},
	}
}
