// Package cli implements the sshm command line interface.
package cli

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/surikata3k/sshm/internal/sshconfig"
	"github.com/surikata3k/sshm/internal/tui"
)

// Build information, set by GoReleaser through -ldflags.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

type app struct {
	configPath string
	custom     bool // --config was given explicitly
}

func (a *app) load() (*sshconfig.Config, error) {
	return sshconfig.Load(a.configPath)
}

func (a *app) save(cfg *sshconfig.Config) error {
	return sshconfig.Save(a.configPath, cfg)
}

// sshConfigFlag returns the -F value to pass to ssh ("" when using the default file).
func (a *app) sshConfigFlag() string {
	if a.custom {
		return a.configPath
	}
	return ""
}

// NewRoot builds the root command.
func NewRoot() *cobra.Command {
	a := &app{}
	root := &cobra.Command{
		Use:   "sshm",
		Short: "Manage your ~/.ssh/config hosts, keys and connections",
		Long: `sshm manages the hosts in your OpenSSH client config (~/.ssh/config),
your SSH keys, and lets you connect quickly.

Run without arguments to open the interactive interface (TUI).`,
		Version:       fmt.Sprintf("%s (commit %s, built %s)", Version, Commit, Date),
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.Flags().Changed("config") {
				a.custom = true
				return nil
			}
			p, err := sshconfig.DefaultPath()
			a.configPath = p
			return err
		},
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return tui.Run(a.configPath, a.sshConfigFlag())
		},
	}
	root.PersistentFlags().StringVarP(&a.configPath, "config", "F", "", "ssh config file (default ~/.ssh/config)")

	root.AddCommand(
		newListCmd(a),
		newShowCmd(a),
		newAddCmd(a),
		newEditCmd(a),
		newRemoveCmd(a),
		newCopyCmd(a),
		newConnectCmd(a),
		newKeysCmd(a),
		newBackupCmd(a),
	)
	return root
}

// Execute runs the CLI and returns the process exit code.
func Execute() int {
	if err := NewRoot().Execute(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode() // propagate ssh's exit code silently
		}
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 1
	}
	return 0
}
