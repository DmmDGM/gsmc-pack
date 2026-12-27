package gsmccli

import (
	"context"
	"fmt"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/urfave/cli/v3"
)

func ListCommand() *cli.Command {
	return &cli.Command{
		Name:  "list",
		Usage: "Lists all tracked and untracked packages in the Minecraft directory",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "type",
				Aliases: []string{"T"},
				Value:   string(gsmclib.AnyType),
				Usage:   "type override",
			},
			&cli.BoolFlag{
				Name:    "installed",
				Aliases: []string{"i"},
				Value:   false,
				Usage:   "installed only",
			},
			&cli.BoolFlag{
				Name:    "long",
				Aliases: []string{"l"},
				Value:   false,
				Usage:   "long format",
			},
			&cli.BoolFlag{
				Name:    "tracked",
				Aliases: []string{"k"},
				Value:   false,
				Usage:   "tracked only",
			},
			&cli.BoolFlag{
				Name:    "untracked",
				Aliases: []string{"u"},
				Value:   false,
				Usage:   "untracked only",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			mcdir, packfilename := cmd.String("mcdir"), cmd.String("packfile")
			instance := gsmclib.ScanInstance(mcdir)
			packfilepath := gsmclib.JoinPackfilepath(mcdir, packfilename)
			packfile, err := gsmclib.ReadPackfile(packfilepath)
			if err != nil {
				return err
			}

			for datapackpath, hash := range instance[gsmclib.DatapackType] {
				pkg, ok := packfile.Packages[hash]
				fmt.Println(datapackpath, hash, pkg, ok)
			}

			for modpath, hash := range instance[gsmclib.ModType] {
				pkg, ok := packfile.Packages[hash]
				fmt.Println(modpath, hash, pkg, ok)
			}

			for pluginpath, hash := range instance[gsmclib.PluginType] {
				pkg, ok := packfile.Packages[hash]
				fmt.Println(pluginpath, hash, pkg, ok)
			}

			for resourcepackpath, hash := range instance[gsmclib.ResourcepackType] {
				pkg, ok := packfile.Packages[hash]
				fmt.Println(resourcepackpath, hash, pkg, ok)
			}

			for shaderpackpath, hash := range instance[gsmclib.ShaderType] {
				pkg, ok := packfile.Packages[hash]
				fmt.Println(shaderpackpath, hash, pkg, ok)
			}

			// fmt.Println("ran 'list'", instance, packfilepath)
			return nil
		},
	}
}
