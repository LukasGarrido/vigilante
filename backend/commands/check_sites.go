package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"
)

type CheckSites struct {
	force bool
}

func (*CheckSites) Name() string        { return "sites:check" }
func (*CheckSites) Description() string { return "Describe the command" }

func (cmd *CheckSites) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&cmd.force, "force", false, "Describe the option")
}

func (cmd *CheckSites) Run(ctx context.Context, c *console.Console) error {
	c.Success("Done.")

	return nil
}
