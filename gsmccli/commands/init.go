package commands

import (
	"context"
	"encoding/json"

	"github.com/dmmdgm/gsmc-pack/gsmccli/internal"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/urfave/cli/v3"
)

func InitCommand() *cli.Command {
	return &cli.Command{
		Name:  "init",
		Usage: "Initializes the GSMC packfile",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "dry",
				Aliases: []string{"d"},
				Value:   false,
				Usage:   "dry run",
			},
			&cli.BoolFlag{
				Name:    "force",
				Aliases: []string{"f"},
				Value:   false,
				Usage:   "force init",
			},
			&cli.BoolFlag{
				Name:    "yes",
				Aliases: []string{"y"},
				Value:   false,
				Usage:   "bypass prompts",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			dry, force, yes := cmd.Bool("dry"), cmd.Bool("new"), cmd.Bool("yes")

			mcdir, packfilename := cmd.String("mcdir"), cmd.String("packfile")
			packfilepath := gsmclib.JoinPackfilepath(mcdir, packfilename)
			packfile, err := gsmclib.ReadPackfile(packfilepath)
			if err == nil {
				if force {
					if !yes && !internal.AskfYes("Packfile '%s' already exists, start over?", packfilepath) {
						return internal.Exitf("Initialization canceled.\n")
					}
				} else {
					if !yes && !internal.AskfYes("Packfile '%s' already exists, reinitialize?", packfilepath) {
						return internal.Exitf("Initialization canceled.\n")
					}
				}
			}

			if packfile = packfile.Initialize(); dry {
				if data, err := json.MarshalIndent(packfile, "", "    "); err != nil {
					return err
				} else {
					return internal.Exitf("%s\n", string(data))
				}
			} else if !yes && !internal.AskfYes("Write to packfile '%s'?", packfilepath) {
				return internal.Exitf("Initialization canceled.\n")
			} else if err = gsmclib.WritePackfile(packfilepath, packfile); err != nil {
				return err
			} else {
				return internal.Exitf("Initialized packfile '%s'!\n", packfilepath)
			}
		},
	}
}
