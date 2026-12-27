package gsmccli

import (
	"context"
	"fmt"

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
				Name:    "new",
				Aliases: []string{"n"},
				Value:   false,
				Usage:   "fresh start",
			},
			&cli.BoolFlag{
				Name:    "yes",
				Aliases: []string{"y"},
				Value:   false,
				Usage:   "skip prompts",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			mcdir, packfilename := cmd.String("mcdir"), cmd.String("packfile")
			packfilepath := gsmclib.JoinPackfilepath(mcdir, packfilename)
			packfile, err := gsmclib.ReadPackfile(packfilepath)
			found := err == nil

			if found {
				if cmd.Bool("new") {
					if !cmd.Bool("yes") && !Confirmf("Packfile '%s' already exists, start over?", packfilepath) {
						fmt.Println("Initialization canceled.")
						return nil
					}

					packfile = gsmclib.InitPackfile()
				} else {
					if !cmd.Bool("yes") && !Confirmf("Packfile '%s' already exists, reinitialize?", packfilepath) {
						fmt.Println("Initialization canceled.")
						return nil
					}

					packfile = gsmclib.ReinitPackfile(packfile)
				}
			} else {
				packfile = gsmclib.InitPackfile()
			}

			if cmd.Bool("dry") {
				data, err := gsmclib.MarshalPackfile(packfile)
				if err != nil {
					return err
				}

				fmt.Println(string(data))
				return nil
			}

			if !cmd.Bool("yes") && !Confirmf("Write to packfile '%s'?", packfilepath) {
				fmt.Println("Initialization canceled.")
				return nil
			}

			err = gsmclib.WritePackfile(packfilepath, packfile)
			if err != nil {
				return err
			}

			fmt.Printf("Initialized packfile '%s'!\n", packfilepath)
			return nil
		},
	}
}
