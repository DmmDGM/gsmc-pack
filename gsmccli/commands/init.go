package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/gsmccli/input"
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

			mcdir, pfpath := cmd.String("mcdir"), cmd.String("packfile")
			if !filepath.IsAbs(pfpath) {
				pfpath = filepath.Join(mcdir, pfpath)
			}

			packfile, err := gsmclib.ReadPackfile(pfpath)
			if err == nil {
				if force {
					if !yes && !input.Yes("Packfile '%s' already exists, start over?", pfpath) {
						fmt.Println("Initialization canceled.")
						return nil
					}
				} else {
					if !yes && !input.Yes("Packfile '%s' already exists, reinitialize?", pfpath) {
						fmt.Println("Initialization canceled.")
						return nil
					}
				}
			}

			if dry {
				if data, err := json.MarshalIndent(packfile, "", "    "); err != nil {
					return err
				} else {
					fmt.Println(string(data))
					return nil
				}
			}

			if !yes && !input.Yes("Write to packfile '%s'?", pfpath) {
				fmt.Println("Initialization canceled.")
				return nil
			}

			if err = gsmclib.WritePackfile(pfpath, packfile); err != nil {
				return err
			} else {
				fmt.Printf("Initialized packfile '%s'!\n", pfpath)
				return nil
			}
		},
	}
}
