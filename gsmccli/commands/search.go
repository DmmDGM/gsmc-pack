package commands

import (
	"context"

	"github.com/dmmdgm/gsmc-pack/gsmccli/internal"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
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
			mcdir, packfilename := cmd.String("mcdir"), cmd.String("packfile")
			packfilepath := gsmclib.JoinPackfilepath(mcdir, packfilename)
			packfile, err := gsmclib.ReadPackfile(packfilepath)
			if err != nil {
				return err
			}

			queries := cmd.StringArgs("queries")
			total := len(queries)

			retries := cmd.Int("retries")

		QueryLoop:
			for index, query := range queries {
				api, id, tag, environment := internal.Query(query)
				registries := internal.AllRegistries.Pick(api.Or(gsmclib.AnyAPI))

				switch true {
				case tag != nil:
					for _, registry := range registries {
						if hash, pkg, err := registry.IDTag(id, *tag, retries); err == nil {
							internal.XprintIndexed(query, index, total,
								func() { internal.XxprintPackage(hash, pkg, packfile.Environment) },
							)
							continue QueryLoop
						}

						if hash, pkg, err := registry.SlugTag(id, *tag, retries); err == nil {
							internal.XprintIndexed(query, index, total,
								func() { internal.XxprintPackage(hash, pkg, packfile.Environment) },
							)
							continue QueryLoop
						}
					}
				case environment != nil:
					searchEnvironment := gsmclib.MonoEnvironment{
						Loader:    environment.Loader.Or(packfile.Environment.Loader),
						MCVersion: environment.MCVersion.Or(packfile.Environment.MCVersion),
						Shader:    environment.Shader.Or(packfile.Environment.Shader),
					}

					for _, registry := range registries {
						hashes, pkgs, err := registry.IDEnvironment(id, searchEnvironment, retries)
						if err == nil && len(hashes) > 0 {
							internal.XprintIndexed(query, index, total,
								func() { internal.XxprintPackage(hashes[0], pkgs[hashes[0]], packfile.Environment) },
							)
							continue QueryLoop
						}

						hashes, pkgs, err = registry.SlugEnvironment(id, searchEnvironment, retries)
						if err == nil && len(hashes) > 0 {
							internal.XprintIndexed(query, index, total,
								func() { internal.XxprintPackage(hashes[0], pkgs[hashes[0]], packfile.Environment) },
							)
							continue QueryLoop
						}
					}
				}

				internal.XprintIndexed(query, index, total,
					func() { internal.XxprintError("No compatible results.") },
				)
			}

			return nil
		},
	}
}
