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
status is read-only: it reads the process table and asks the taia broker for
the session list. ledger keeps a name-to-session-id map in a file you name; it
does not contact the broker or signal any process.`,
	}
	cmd.AddCommand(newFleetStatusCmd(), newFleetLedgerCmd(), newFleetDeadlinesCmd())
	return cmd
}

func newFleetDeadlinesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "deadlines",
		Short: "Print the per-task nudge and wrap-up deadlines from spec/fleet.yaml",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := fleet.LoadDeadlines()
			if err != nil {
				return fmt.Errorf("harnez fleet deadlines: %w", err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "nudge %s\nwrap-up %s\n", d.Nudge, d.WrapUp)
			return nil
		},
	}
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

func newFleetLedgerCmd() *cobra.Command {
	var path string
	cmd := &cobra.Command{
		Use:   "ledger",
		Short: "Keep the session name to session id map in a file",
		Long: `ledger records which session id each taia session name currently has.
Session ids change when a session restarts, so the name is the stable key.
The file is always given with --ledger; there is no default location.`,
	}
	cmd.PersistentFlags().StringVar(&path, "ledger", "", "ledger file to read or update (required)")
	_ = cmd.MarkPersistentFlagRequired("ledger")

	cmd.AddCommand(&cobra.Command{
		Use:   "set NAME ID",
		Short: "Record or replace the session id for NAME",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			l, err := fleet.LoadLedger(path)
			if err != nil {
				return fmt.Errorf("harnez fleet ledger set: %w", err)
			}
			l[args[0]] = args[1]
			if err := l.Save(path); err != nil {
				return fmt.Errorf("harnez fleet ledger set: %w", err)
			}
			return nil
		},
	}, &cobra.Command{
		Use:   "get NAME",
		Short: "Print the session id recorded for NAME",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			l, err := fleet.LoadLedger(path)
			if err != nil {
				return fmt.Errorf("harnez fleet ledger get: %w", err)
			}
			id, ok := l[args[0]]
			if !ok {
				return fmt.Errorf("harnez fleet ledger get: no session recorded for %q", args[0])
			}
			fmt.Fprintln(cmd.OutOrStdout(), id)
			return nil
		},
	}, &cobra.Command{
		Use:   "list",
		Short: "Print NAME ID for every recorded session, sorted by name",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			l, err := fleet.LoadLedger(path)
			if err != nil {
				return fmt.Errorf("harnez fleet ledger list: %w", err)
			}
			for _, name := range l.Names() {
				fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", name, l[name])
			}
			return nil
		},
	})
	return cmd
}
