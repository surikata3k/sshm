package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/surikata3k/sshm/internal/keys"
	"github.com/surikata3k/sshm/internal/sshexec"
)

func newKeysCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "keys",
		Aliases: []string{"key"},
		Short:   "List, generate and install SSH keys",
	}
	cmd.AddCommand(newKeysListCmd(), newKeysGenCmd(a), newKeysCopyCmd(a))
	return cmd
}

// resolveKey accepts a key name in ~/.ssh (id_ed25519) or a path, and returns
// the public key path.
func resolveKey(nameOrPath string) (string, error) {
	p := nameOrPath
	if !strings.ContainsAny(p, `/\`) {
		dir, err := keys.Dir()
		if err != nil {
			return "", err
		}
		p = filepath.Join(dir, p)
	}
	if !strings.HasSuffix(p, ".pub") {
		p += ".pub"
	}
	if _, err := os.Stat(p); err != nil {
		return "", fmt.Errorf("public key %s not found", p)
	}
	return p, nil
}

func newKeysListCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List key pairs in ~/.ssh",
		Args:    cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			dir, err := keys.Dir()
			if err != nil {
				return err
			}
			ks, err := keys.List(dir)
			if err != nil {
				return err
			}
			if asJSON {
				if ks == nil {
					ks = []keys.Key{}
				}
				return printJSON(ks)
			}
			if len(ks) == 0 {
				fmt.Println("No keys found in", dir, "- create one with: sshm keys gen")
				return nil
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "NAME\tTYPE\tFINGERPRINT\tCOMMENT")
			for _, k := range ks {
				name := k.Name
				if k.PrivatePath == "" {
					name += " (public only)"
				}
				fmt.Fprintf(w, "%s\t%s %d\t%s\t%s\n", name, k.Type, k.Bits, k.Fingerprint, k.Comment)
			}
			return w.Flush()
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	return cmd
}

func newKeysGenCmd(a *app) *cobra.Command {
	var (
		typ, comment, forHost string
		noPass                bool
	)
	cmd := &cobra.Command{
		Use:   "gen [name]",
		Short: "Generate a new key pair with ssh-keygen",
		Example: `  sshm keys gen                       # ~/.ssh/id_ed25519
  sshm keys gen github -C "me@laptop"
  sshm keys gen web1_key --for web1   # also set IdentityFile on host web1`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			name := "id_" + typ
			if len(args) == 1 {
				name = args[0]
			}
			path := name
			if !strings.ContainsAny(name, `/\`) {
				dir, err := keys.Dir()
				if err != nil {
					return err
				}
				path = filepath.Join(dir, name)
			}
			opts := keys.GenerateOptions{Path: path, Type: typ, Comment: comment}
			if noPass {
				empty := ""
				opts.Passphrase = &empty
			}
			c, err := keys.GenerateCmd(opts)
			if err != nil {
				return err
			}
			if err := sshexec.Attach(c).Run(); err != nil {
				return err
			}
			if forHost != "" {
				cfg, err := a.load()
				if err != nil {
					return err
				}
				b, err := cfg.Find(forHost)
				if err != nil {
					return err
				}
				b.Set("IdentityFile", path)
				b.Set("IdentitiesOnly", "yes")
				if err := a.save(cfg); err != nil {
					return err
				}
				fmt.Printf("Host %q now uses %s. Install it on the server with: sshm keys copy %s %s\n", forHost, path, name, forHost)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&typ, "type", "ed25519", "key type: ed25519, rsa or ecdsa")
	cmd.Flags().StringVarP(&comment, "comment", "C", "", "key comment")
	cmd.Flags().StringVar(&forHost, "for", "", "set this key as IdentityFile of the given host")
	cmd.Flags().BoolVar(&noPass, "no-passphrase", false, "create the key without a passphrase")
	_ = cmd.RegisterFlagCompletionFunc("for", completeHosts(a))
	return cmd
}

func newKeysCopyCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "copy <key> <alias>",
		Short: "Install a public key on a server (like ssh-copy-id)",
		Long: `Appends the public key to ~/.ssh/authorized_keys on the server, if it is not
already there. You will be asked for the server password once.
Works with Linux/macOS/BSD servers (POSIX shell).`,
		Example: "  sshm keys copy id_ed25519 web1",
		Args:    cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			pub, err := resolveKey(args[0])
			if err != nil {
				return err
			}
			bin, err := sshexec.Binary()
			if err != nil {
				return err
			}
			var sshArgs []string
			if f := a.sshConfigFlag(); f != "" {
				sshArgs = append(sshArgs, "-F", f)
			}
			sshArgs = append(sshArgs, args[1])
			c, err := keys.CopyIDCmd(bin, sshArgs, pub)
			if err != nil {
				return err
			}
			return sshexec.Attach(c).Run()
		},
	}
}
