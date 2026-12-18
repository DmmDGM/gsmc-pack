package action

import (
	"context"
	"fmt"
	"log"
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/gsmcp"
	"github.com/urfave/cli/v3"
)

func InitCommand() *cli.Command {
	return &cli.Command{
		Name:  "init",
		Usage: "Initializes or updates the GSMC packfile",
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
				Usage:   "skip confirmation",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			dirpath, filename := cmd.String("mcdir"), cmd.String("packfile")
			srcpath := filepath.Join(dirpath, filename)
			packfile, _ := gsmcp.ReadPackfile(srcpath)

			exists := packfile != nil
			if !exists {
				packfile = gsmcp.InitPackfile()
			}

			if cmd.Bool("dry") {
				data, err := gsmcp.MarshalPackfile(packfile)
				if err != nil {
					log.Fatal(err)
				}

				fmt.Println(string(data))
				return nil
			}

			if !cmd.Bool("yes") {
				if exists {
					fmt.Printf("Packfile '%s' already exists, update instead? [y/N] ", filename)
				} else {
					fmt.Printf("Ready to initialize new packfile '%s'? [y/N] ", filename)
				}

				var confirm string
				fmt.Scanln(&confirm)
				if confirm != "y" && confirm != "Y" {
					fmt.Printf("Operation canceled!\n")
					return nil
				}
			}

			err := gsmcp.WritePackfile(srcpath, packfile)
			if err != nil {
				log.Fatal(err)
			}

			if exists {
				fmt.Printf("Updated existing packfile '%s'\n", filename)
			} else {
				fmt.Printf("Initialized new packfile '%s'\n", filename)
			}
			return nil
		},
	}
}
