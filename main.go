package main

import (
	"context"
	"log"
	"os"

	"github.com/dmmdgm/gsmc-pack/gsmccli/app"
)

func main() {
	if err := app.New().Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
