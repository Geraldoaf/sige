package cmd

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"sige/internal/api"
)

func newAPIFlagSet(port *string) *flag.FlagSet {
	fs := flag.NewFlagSet("api", flag.ContinueOnError)
	fs.StringVar(port, "port", "8080", "API server port")
	fs.StringVar(port, "p", "8080", "API server port (shorthand)")
	return fs
}

func runAPI(args []string) error {
	var apiPort string
	fs := newAPIFlagSet(&apiPort)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	bootstrapPrivileged()

	fmt.Fprintf(os.Stderr, "[sige] Starting server on port %s...\n", apiPort)
	api.StartServer(apiPort)
	return nil
}
