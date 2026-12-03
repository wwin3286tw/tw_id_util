package main

import (
	"os"

	"github.com/wwin3286tw/tw_id_util/internal/cli"
)

func main() {
	os.Exit(cli.ExitCode(cli.RunAs(os.Args[0], os.Args[1:], os.Stdout, os.Stderr), os.Stderr))
}
