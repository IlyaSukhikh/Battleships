package main

import (
	"log"
	"os"
)

func main() {

	app := NewApp()

	if err := app.Run(); err != nil {
		log.Fatalf("Game error: %v\n", err)
	}

	os.Exit(0)
}
