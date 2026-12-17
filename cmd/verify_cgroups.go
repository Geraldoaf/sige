package cmd

import (
	"errors"
	"flag"
	"fmt"
	"sige/internal/cgroups"
)

func runVerifyCgroups(args []string) error {
	fs := flag.NewFlagSet("cgroups-version", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	mode := cgroups.GetCgroupsMode()
	fmt.Printf("cgroup version: %s\n", mode)
	return nil
}
