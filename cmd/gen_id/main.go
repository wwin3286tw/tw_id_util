package main

import (
	"os"

	"github.com/wwin3286tw/tw_id_util/internal/cli"
)

// Compatibility entry point. Prefer id-utils identity generate.
func main() { os.Exit(cli.ExitCode(cli.RunGenerate(os.Args[1:], os.Stdout, os.Stderr), os.Stderr)) }
