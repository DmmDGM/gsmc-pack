package main

import (
	"context"
	"log"
	"os"

	"github.com/dmmdgm/gsmc-pack/gsmccli"
)

func main() {
	if err := gsmccli.New().Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
