package action

import (
	"context"
	"fmt"
	"log"

	"github.com/dmmdgm/gsmc-pack/modrinth"
	"github.com/urfave/cli/v3"
)

func AddCommand() *cli.Command {
	return &cli.Command{
		Name:  "add",
		Usage: "Adds and installs a new package to the GSMC packfile",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Println("ran 'add'")
			a, err := modrinth.VersionFromSha1("d93d7a03c15a642fa88c84d67bdca0d90a011efe3", 5)

			if err != nil {
				log.Fatal(err)
			}

			fmt.Printf("%+v\n", a)
			return nil
		},
	}
}
