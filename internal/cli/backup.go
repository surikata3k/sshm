package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/surikata3k/sshm/internal/sshconfig"
)

func newBackupCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "backup",
		Short: "List or restore automatic backups of the config file",
		Long: fmt.Sprintf(`sshm saves a backup of the config before every change and keeps the
last %d next to the file (config.sshm-<timestamp>.bak).`, sshconfig.MaxBackups),
	}
	cmd.AddCommand(&cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List backups, newest first",
		Args:    cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			bs := sshconfig.Backups(a.configPath)
			if len(bs) == 0 {
				fmt.Println("No backups yet.")
				return nil
			}
			for i, b := range bs {
				fmt.Printf("%2d  %s\n", i+1, filepath.Base(b))
			}
			return nil
		},
	}, &cobra.Command{
		Use:   "restore [number]",
		Short: "Restore a backup (default: the newest one)",
		Long:  "Restore a backup by its number in 'sshm backup list'. The current config is itself backed up first, so a restore can be undone.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			bs := sshconfig.Backups(a.configPath)
			n := 1
			if len(args) == 1 {
				var err error
				if n, err = strconv.Atoi(args[0]); err != nil {
					return fmt.Errorf("invalid backup number %q", args[0])
				}
			}
			if n < 1 || n > len(bs) {
				return fmt.Errorf("no backup number %d (there are %d)", n, len(bs))
			}
			data, err := os.ReadFile(bs[n-1])
			if err != nil {
				return err
			}
			if err := sshconfig.Save(a.configPath, sshconfig.Parse(string(data))); err != nil {
				return err
			}
			fmt.Println("Restored", filepath.Base(bs[n-1]))
			return nil
		},
	})
	return cmd
}
