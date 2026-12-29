package commands

import (
	"context"

	"github.com/dmmdgm/gsmc-pack/gsmccli/internal"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility"
	"github.com/urfave/cli/v3"
)

func SearchCommand() *cli.Command {
	return &cli.Command{
		Name:  "search",
		Usage: "Finds a package in online registries from a search query",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:        "api",
				Aliases:     []string{"A"},
				Value:       string(gsmclib.UnknownAPI),
				Usage:       "api override",
				HideDefault: true,
			},
			&cli.StringFlag{
				Name:        "loader",
				Aliases:     []string{"L"},
				Value:       string(gsmclib.UnknownLoader),
				Usage:       "loader override",
				HideDefault: true,
			},
			&cli.StringFlag{
				Name:        "mcversion",
				Aliases:     []string{"V"},
				Value:       string(gsmclib.UnknownMCVersion),
				Usage:       "mcversion override",
				HideDefault: true,
			},
			&cli.StringFlag{
				Name:        "shader",
				Aliases:     []string{"S"},
				Value:       string(gsmclib.UnknownShader),
				Usage:       "shader override",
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
				Name: "queries",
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

			queries := cmd.StringArgs("queries")
			total := len(queries)

			retries := cmd.Int("retries")
			overrideAPI := gsmclib.CoerceAPI(cmd.String("api")).Or(gsmclib.AnyAPI)
			overrideLoader := gsmclib.CoerceLoader(cmd.String("loader"))
			overrideMCVersion := gsmclib.CoerceMCVersion(cmd.String("mcversion"))
			overrideShader := gsmclib.CoerceShader(cmd.String("shader"))

		QueryLoop:
			for index, query := range queries {
				api, id, tag, environment := gsmclib.ParseQuery(query)
				registries := internal.PickRegistries(api.Or(overrideAPI))

				switch true {
				case tag != nil:
					for _, registry := range registries {
						if hash, pkg, err := registry.FetchPackageFromIDTag(id, *tag, retries); err == nil {
							internal.XprintBlock(query, index, total,
								func() { internal.XxprintPackage(hash, pkg, packfile.Environment) },
							)
							continue QueryLoop
						}

						if hash, pkg, err := registry.FetchPackageFromSlugTag(id, *tag, retries); err == nil {
							internal.XprintBlock(query, index, total,
								func() { internal.XxprintPackage(hash, pkg, packfile.Environment) },
							)
							continue QueryLoop
						}
					}
				case environment != nil:
					searchEnvironment := gsmclib.MonoEnvironment{
						Loader:    environment.Loader.Or(overrideLoader).Or(packfile.Environment.Loader),
						MCVersion: environment.MCVersion.Or(overrideMCVersion).Or(packfile.Environment.MCVersion),
						Shader:    environment.Shader.Or(overrideShader).Or(packfile.Environment.Shader),
					}

					for _, registry := range registries {
						hashes, pkgs, err := registry.FetchPackagesFromIDEnvironment(id, searchEnvironment, retries)
						if err == nil && len(hashes) > 0 {
							internal.XprintBlock(query, index, total,
								func() { internal.XxprintPackage(hashes[0], pkgs[hashes[0]], packfile.Environment) },
							)
							continue QueryLoop
						}

						hashes, pkgs, err = registry.FetchPackagesFromSlugEnvironment(id, searchEnvironment, retries)
						if err == nil && len(hashes) > 0 {
							internal.XprintBlock(query, index, total,
								func() { internal.XxprintPackage(hashes[0], pkgs[hashes[0]], packfile.Environment) },
							)
							continue QueryLoop
						}
					}
				}

				internal.XprintBlock(query, index, total,
					func() { internal.XxprintError("No compatible results.") },
				)
			}

			return nil
		},
	}
}
