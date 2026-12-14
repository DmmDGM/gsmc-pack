package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/dmmdgm/gsmc-pack/gsmcp"
	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name:    "gsmc-pack",
		Usage:   ":3",
		Version: "v1.0.0",
		Commands: []*cli.Command{
			{
				Name:  "init",
				Usage: "Initializes or upgrades the GSMC packfile ('gsmc-pack.json')",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    "dry",
						Aliases: []string{"d"},
						Value:   false,
						Usage:   "dry run",
					},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					dirpath, err := os.Getwd()
					if err != nil {
						log.Panic(err)
					}

					exists := true
					packfile, err := gsmcp.ReadPackfileLatest(dirpath)
					if err != nil {
						exists = false
						packfile = gsmcp.InitPackfileLatest()
					}

					if cmd.Bool("dry") {
						data, err := gsmcp.MarshalPathfileLatest(packfile)
						if err != nil {
							log.Panic(err)
						}

						fmt.Println(string(data))
						return nil
					}

					gsmcp.WritePackfileLatest(dirpath, packfile)
					if exists {
						fmt.Println("gsmc-pack: Updated existing 'gsmc-pack.json'")
					} else {
						fmt.Println("gsmc-pack: Initialized new 'gsmc-pack.json'")
					}
					return nil
				},
			},
			{
				Name:  "sync",
				Usage: "Installs all tracked packages in the GSMC packfile",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Println("ran 'sync'")
					return nil
				},
			},
			{
				Name:  "add",
				Usage: "Adds and installs a new package to the GSMC packfile",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Println("ran 'add'")
					return nil
				},
			},
			{
				Name:  "update",
				Usage: "Updates and reinstalls a tracked package in the GSMC packfile",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Println("ran 'update'")
					return nil
				},
			},
			{
				Name:  "test",
				Usage: "Checks environment requirements for a tracked package in the GSMC packfile",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Println("ran 'test'")
					return nil
				},
			},
			{
				Name:  "remove",
				Usage: "Removes and uninstalls a tracked package from the GSMC packfile",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Println("ran 'remove'")
					return nil
				},
			},
			{
				Name:  "stat",
				Usage: "Displays statistical information about the pack (Minecraft instance)",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Println("ran 'stat'")
					return nil
				},
			},
			{
				Name:  "list",
				Usage: "Lists all tracked and untracked packages in the pack",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Println("ran 'list'")
					return nil
				},
			},
			{
				Name:  "info",
				Usage: "Displays internal metadata for an existing package file",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Println("ran 'info'")
					return nil
				},
			},
			{
				Name:  "file",
				Usage: "Finds a package in online registries from an existing package file",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Println("ran 'file'")
					return nil
				},
			},
			{
				Name:  "search",
				Usage: "Finds a package in online registries from a search query",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Println("ran 'search'")
					return nil
				},
			},
			{
				Name:  "track",
				Usage: "Adds an untracted package in the pack to the GSMC packfile",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Println("ran 'track'")
					return nil
				},
			},
			{
				Name:  "trackall",
				Usage: "Adds all untracked packages in the pack to the GSMC packfile",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Println("ran 'trackall'")
					return nil
				},
			},
			{
				Name:  "migrate",
				Usage: "Migrates and reinstalls all tracked packages to a new environment",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Println("ran 'migrate'")
					return nil
				},
			},
			{
				Name:  "cache",
				Usage: "Modifies the caching behavior of GSMC Pack",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Println("ran 'cache'")
					return nil
				},
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
