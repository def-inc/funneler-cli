package main

import "github.com/def-inc/funnel/cli/internal/cli"

var version = "dev"

func main() {
	cli.SetVersion(version)
	cli.Execute()
}
