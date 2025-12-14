// application.go
package main

import (
	"huegollama/hue"
	"log"
)

type App struct {
	Bridge hue.Bridge
}

// NewApp initializes and returns the App struct with the connected bridge.
func NewApp(ip, username string) *App {
	// Initialize the Bridge Bridge client
	bridge, err := hue.GetBridge(ip, username)
	if err != nil {
		log.Fatalf("Failed to connect or authenticate with Bridge Bridge: %v", err)
	}

	return &App{
		Bridge: *bridge,
	}
}
