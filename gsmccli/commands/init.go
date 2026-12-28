package commands

import (
	"context"
	"fmt"

	"github.com/dmmdgm/gsmc-pack/gsmccli/internal"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility"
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
			packfilepath := utility.JoinFilepaths(mcdir, packfilename)
			packfile, err := gsmclib.ReadPackfile(packfilepath)
			found := err == nil

			if found {
				if cmd.Bool("new") {
					if !cmd.Bool("yes") && !internal.AskfYes("Packfile '%s' already exists, start over?", packfilepath) {
						fmt.Println("Initialization canceled.")
						return nil
					} else {
						packfile = gsmclib.NewPackfile()
					}
				} else {
					if !cmd.Bool("yes") && !internal.AskfYes("Packfile '%s' already exists, reinitialize?", packfilepath) {
						fmt.Println("Initialization canceled.")
						return nil
					} else {
						packfile = packfile.WithoutUnknown()
					}
				}
			} else {
				packfile = gsmclib.NewPackfile()
			}

			if cmd.Bool("dry") {
				if data, err := gsmclib.MarshalPackfile(packfile); err != nil {
					return err
				} else {
					fmt.Println(string(data))
					return nil
				}
			}

			if !cmd.Bool("yes") && !internal.AskfYes("Write to packfile '%s'?", packfilepath) {
				fmt.Println("Initialization canceled.")
				return nil
			}

			if err = gsmclib.WritePackfile(packfilepath, packfile); err != nil {
				return err
			} else {
				fmt.Printf("Initialized packfile '%s'!\n", packfilepath)
				return nil
			}
		},
	}
}
