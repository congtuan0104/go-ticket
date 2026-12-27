package main

import (
	"context"
	"log"

	"github.com/congtuan0104/go-ticket/internal/app"
)

func main() {
	ctx := context.Background()

	defer app.Shutdown()

	if err := app.Bootstrap(ctx); err != nil {
		log.Fatal(err)
	}

	// return app.RunAPI(ctx)
}
