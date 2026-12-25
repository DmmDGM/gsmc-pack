package action

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/gsmcp"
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
				Name:    "yes",
				Aliases: []string{"y"},
				Value:   false,
				Usage:   "always yes",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			dirpath, filename := cmd.String("mcdir"), cmd.String("packfile")
			srcpath := filepath.Join(dirpath, filename)

			packfile, err := gsmcp.ReadPackfile(srcpath)
			if err != nil {
				packfile = gsmcp.InitPackfile()
			} else {
				if !cmd.Bool("yes") {
					var confirm string
					fmt.Printf("Packfile '%s' already exists, reinitialize? [y/N] ", filename)
					if fmt.Scanln(&confirm); !(confirm == "y" || confirm == "Y") {
						fmt.Println("Initialization canceled!")
						return nil
					}
				}

				packfile = gsmcp.ReinitPackfile(packfile)
			}

			if cmd.Bool("dry") {
				if data, err := gsmcp.MarshalPackfile(packfile); err != nil {
					return err
				} else {
					fmt.Println(string(data))
					return nil
				}
			}

			if err = gsmcp.WritePackfile(srcpath, packfile); err != nil {
				return err
			} else {
				fmt.Printf("Initialized packfile '%s'\n", filename)
				return nil
			}
		},
	}
}
