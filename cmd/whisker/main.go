package main

import (
	"github.com/135yshr/meow/internal/cli"
	"github.com/135yshr/meow/pkg/dialect"
)

// Stamped by the release build.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	cli.Main(dialect.Whisker, cli.BuildInfo{Version: version, Commit: commit, Date: date})
}
