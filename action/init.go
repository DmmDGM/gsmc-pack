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
				Usage:   "skip confirmations",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			dirpath, filename := cmd.String("mcdir"), cmd.String("packfile")
			srcpath := filepath.Join(dirpath, filename)

			packfile, err := gsmcp.ReadPackfile(srcpath)
			if err != nil {
				initPackfile := gsmcp.InitPackfile()
				packfile = &initPackfile
			} else if !cmd.Bool("yes") {
				var confirm string
				fmt.Printf("Packfile '%s' already exists, reinitialize? [y/N] ", filename)
				if fmt.Scanln(&confirm); !(confirm == "y" || confirm == "Y") {
					fmt.Println("Initialization canceled!")
					return nil
				}

				reinitPackfile := gsmcp.ReinitPackfile(*packfile)
				packfile = &reinitPackfile
			}

			if cmd.Bool("dry") {
				data, err := gsmcp.MarshalPackfile(*packfile)
				if err != nil {
					return err
				}

				fmt.Println(string(data))
			} else {
				err = gsmcp.WritePackfile(srcpath, *packfile)
				if err != nil {
					return err
				}

				fmt.Printf("Initialized packfile '%s'\n", filename)
			}

			return nil
		},
	}
}
