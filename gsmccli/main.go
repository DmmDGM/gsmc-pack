package gsmccli

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/modrinth"
	"github.com/urfave/cli/v3"
)

var (
	Registries map[gsmclib.API]gsmclib.Registry = map[gsmclib.API]gsmclib.Registry{
		gsmclib.ModrinthAPI: modrinth.ModrinthRegistry{},
	}
)

func Hprintf(header string, indent, padding int, format string, args ...any) {
	Hprinth(header, indent, padding)

	fmt.Printf(format, args...)
}

func Hprinth(header string, indent, padding int) {
	prefix := strings.Repeat(" ", indent*4)
	postfix := strings.Repeat(" ", padding-len(header))

	fmt.Print(prefix + header + postfix)
}

func Hprintsw[T comparable](header string, indent, padding int, slice []T, wrap int) {
	for index, value := range slice {
		if index == 0 {
			Hprinth(header, indent, padding)
		} else if index%wrap == 0 {
			Hprinth("", indent, padding)
		}

		fmt.Print(value)

		if index == len(slice)-1 {
			fmt.Print("\n")
		} else if index%wrap == wrap-1 {
			fmt.Print(",\n")
		} else {
			fmt.Print(", ")
		}
	}

	if len(slice) == 0 {
		fmt.Print("\n")
	}
}

func Hprintswt[T comparable](header string, indent, padding int, slice []T, wrap int, target T) {
	for index, value := range slice {
		if index == 0 {
			Hprinth(header, indent, padding)
		} else if index%wrap == 0 {
			Hprinth("", indent, padding)
		}

		fmt.Print(value)
		if value == target {
			fmt.Print("*")
		}

		if index == len(slice)-1 {
			fmt.Print("\n")
		} else if index%wrap == wrap-1 {
			fmt.Print(",\n")
		} else {
			fmt.Print(", ")
		}
	}

	if len(slice) == 0 {
		fmt.Print("\n")
	}
}

func New() *cli.Command {
	dirpath, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	return &cli.Command{
		Name:    "gsmc-pack",
		Usage:   ":3",
		Version: gsmclib.BuildVersion,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "mcdir",
				Aliases: []string{"m"},
				Value:   dirpath,
				Usage:   "Minecraft directory",
			},
			&cli.StringFlag{
				Name:    "packfile",
				Aliases: []string{"p"},
				Value:   gsmclib.DefaultPackfileFilename,
				Usage:   "packfile filepath",
			},
			&cli.IntFlag{
				Name:    "parallel",
				Aliases: []string{"l"},
				Value:   3,
				Usage:   "parallel downloads",
			},
			&cli.IntFlag{
				Name:    "retries",
				Aliases: []string{"r"},
				Value:   5,
				Usage:   "ratelimit retries",
			},
		},
		Commands: []*cli.Command{
			InitCommand(),
			SyncCommand(),
			AddCommand(),
			UpdateCommand(),
			TestCommand(),
			RemoveCommand(),
			StatCommand(),
			ListCommand(),
			InfoCommand(),
			FileCommand(),
			SearchCommand(),
			TrackCommand(),
			TrackallCommand(),
			MigrateCommand(),
			CacheCommand(),
		},
		UseShortOptionHandling: true,
	}
}
