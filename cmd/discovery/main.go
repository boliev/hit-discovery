package main

import (
	"github.com/boliev/hit-discovery/internal/application"
)

func main() {
	app := application.NewDiscovery()
	app.Start()
}
