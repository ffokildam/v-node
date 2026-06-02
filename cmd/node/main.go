package main

import (
	"context"
	"log"

	"github.com/ffokildam/v-node/app"
)

func main() {
	ctx := context.Background()

	if err := app.Run(ctx); err != nil {
		log.Fatalf("application stopped with error: %v", err)
	}
}
