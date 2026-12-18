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
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			dirpath, filename := cmd.String("mcdir"), cmd.String("packfile")
			srcpath := filepath.Join(dirpath, filename)

			exists := true
			packfile, err := gsmcp.ReadPackfile(srcpath)
			if err != nil {
				exists = false
				packfile = gsmcp.InitPackfile()
			}

			if cmd.Bool("dry") {
				data, err := gsmcp.MarshalPackfile(packfile)
				if err != nil {
					log.Panic(err)
				}

				fmt.Println(string(data))
				return nil
			}

			err = gsmcp.WritePackfile(srcpath, packfile)
			if err != nil {
				log.Panic(err)
			}

			if exists {
				fmt.Printf("gsmc-pack: Updated existing '%s'\n", filename)
			} else {
				fmt.Printf("gsmc-pack: Initialized new '%s'\n", filename)
			}
			return nil
		},
	}
}
