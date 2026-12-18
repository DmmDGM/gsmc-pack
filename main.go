package main

import (
	"context"
	"log"
	"os"

	"github.com/dmmdgm/gsmc-pack/action"
)

func main() {
	app := action.App()

	if err := app.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
