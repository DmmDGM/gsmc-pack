package gsmccli

import (
	"context"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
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
			overrideAPI := gsmclib.MapStringToAPI(cmd.String("api"))
			overrideLoader := gsmclib.MapStringToLoader(cmd.String("loader"))
			overrideMCVersion := gsmclib.MapStringToMCVersion(cmd.String("mcversion"))
			overrideShader := gsmclib.MapStringToShader(cmd.String("shader"))

			mcdir, packfilename := cmd.String("mcdir"), cmd.String("packfile")
			packfilepath := gsmclib.JoinPackfilepath(mcdir, packfilename)
			packfile, err := gsmclib.ReadPackfile(packfilepath)
			if err != nil {
				return err
			}

			retries := cmd.Int("retries")

			queries := cmd.StringArgs("queries")
			total := len(queries)

		QueryLoop:
			for index, query := range queries {
				api, id, tag, environment := gsmclib.ParseQuery(query)
				registries := PickRegistries([]gsmclib.API{api.Otherwise(overrideAPI).Otherwise(gsmclib.AnyAPI)})

				switch true {
				case tag != nil:
					for _, registry := range registries {
						hash, pkg, err := registry.FetchPackageFromIDTag(id, *tag, retries)
						if err == nil {
							PrintFoundPackage(query, index, total, hash, pkg, packfile.Environment)
							continue QueryLoop
						}

						hash, pkg, err = registry.FetchPackageFromSlugTag(id, *tag, retries)
						if err == nil {
							PrintFoundPackage(query, index, total, hash, pkg, packfile.Environment)
							continue QueryLoop
						}
					}
				case environment != nil:
					searchEnvironment := gsmclib.MonoEnvironment{
						Loader:    environment.Loader.Otherwise(overrideLoader).Otherwise(packfile.Environment.Loader),
						MCVersion: environment.MCVersion.Otherwise(overrideMCVersion).Otherwise(packfile.Environment.MCVersion),
						Shader:    environment.Shader.Otherwise(overrideShader).Otherwise(packfile.Environment.Shader),
					}

					for _, registry := range registries {
						hashes, pkgs, err := registry.FetchPackagesFromIDEnvironment(id, searchEnvironment, retries)
						if err == nil && len(hashes) > 0 {
							PrintFoundPackage(query, index, total, hashes[0], pkgs[hashes[0]], packfile.Environment)
							continue QueryLoop
						}

						hashes, pkgs, err = registry.FetchPackagesFromSlugEnvironment(id, searchEnvironment, retries)
						if err == nil && len(hashes) > 0 {
							PrintFoundPackage(query, index, total, hashes[0], pkgs[hashes[0]], packfile.Environment)
							continue QueryLoop
						}
					}
				}

				PrintMissingPackage(query, index, total)
			}

			return nil
		},
	}
}
