package commands

import (
	"context"
	"path/filepath"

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
			queries, retries := cmd.StringArgs("queries"), cmd.Int("retries")

			mcdir, srcpath := cmd.String("mcdir"), cmd.String("packfile")
			if !filepath.IsAbs(srcpath) {
				srcpath = filepath.Join(mcdir, srcpath)
			}
			packfile, err := gsmclib.ReadPackfile(srcpath)
			if err != nil {
				return err
			}

		QueryLoop:
			for index, query := range queries {
				switch api, id, tag, environment := internal.Query(query); true {
				case tag != nil:
					for _, registry := range internal.Registry(api) {
						if hash, pkg, err := registry.IDTag(id, *tag, retries); err == nil {
							internal.XprintIndexed(query, index, len(queries),
								func() { internal.XxprintPackage(hash, pkg, packfile) },
							)
							continue QueryLoop
						}

						if hash, pkg, err := registry.SlugTag(id, *tag, retries); err == nil {
							internal.XprintIndexed(query, index, len(queries),
								func() { internal.XxprintPackage(hash, pkg, packfile) },
							)
							continue QueryLoop
						}
					}
				case environment != nil:
					override := gsmclib.MonoEnvironment{
						Loader:    gsmclib.EnsureLoader(environment.Loader, packfile.Environment.Loader),
						MCVersion: gsmclib.EnsureMCVersion(environment.MCVersion, packfile.Environment.MCVersion),
						Shader:    gsmclib.EnsureShader(environment.Shader, packfile.Environment.Shader),
					}

					for _, registry := range internal.Registry(api) {
						hashes, pkgs, err := registry.IDEnvironment(id, override, retries)
						if err == nil && len(hashes) > 0 {
							internal.XprintIndexed(query, index, len(queries),
								func() { internal.XxprintPackage(hashes[0], pkgs[hashes[0]], packfile) },
							)
							continue QueryLoop
						}

						hashes, pkgs, err = registry.SlugEnvironment(id, override, retries)
						if err == nil && len(hashes) > 0 {
							internal.XprintIndexed(query, index, len(queries),
								func() { internal.XxprintPackage(hashes[0], pkgs[hashes[0]], packfile) },
							)
							continue QueryLoop
						}
					}
				}

				internal.XprintIndexed(query, index, len(queries),
					func() { internal.XxprintError("No compatible results.") },
				)
			}

			return nil
		},
	}
}
