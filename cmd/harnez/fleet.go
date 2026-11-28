package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"ubunatic.com/harnez/internal/fleet"
)

// fleetProcRoot is the procfs root the fleet commands read. Tests point it at
// a fake process tree; production always uses /proc.
var fleetProcRoot = "/proc"

func newFleetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fleet",
		Short: "Inspect taia worker sessions for the fleet workflow",
		Long: `fleet inspects the taia worker sessions that a fleet manager drives.
It is read-only: it reads the process table and asks the taia broker for
the session list, and it never sends messages or signals.`,
	}
	cmd.AddCommand(newFleetStatusCmd())
	return cmd
}

func newFleetStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status [NAME...]",
		Short: "Print busy, idle or absent for each taia session",
		Long: `status prints "NAME STATE" for each session, where STATE is:

  busy    the session has a descendant process that is not a taia-* plugin
  idle    the session runs, but only taia-* plugin children (or none)
  absent  no taia process carries --name NAME

With no NAME arguments, the names come from 'taia broker sessions'.
This replaces scripts/fleet/busy.sh.`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			names := args
			if len(names) == 0 {
				listed, err := fleet.ListBrokerSessions(cmd.Context())
				if err != nil {
					return fmt.Errorf("harnez fleet status: %w", err)
				}
				names = listed
			}
			table, err := fleet.ReadProcTable(fleetProcRoot)
			if err != nil {
				return fmt.Errorf("harnez fleet status: %w", err)
			}
			for _, e := range table.Status(names) {
				fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", e.Name, e.State)
			}
			return nil
		},
	}
}
