package main

import (
	"log"
	"os"

	"go_library/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Printf("App failed: %v\n", err)
		os.Exit(1)
	}
}
