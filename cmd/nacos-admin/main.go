// Command nacos-admin is an agent-friendly CLI for the Nacos 3.x Admin API.
package main

import (
	"os"

	"github.com/devcxl/nacos-admin-cli/internal/cli"
)

// version is injected at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	app := cli.New(version)
	os.Exit(app.Run(os.Args[1:]))
}
