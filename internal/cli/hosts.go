package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/surikata3k/sshm/internal/sshconfig"
	"github.com/surikata3k/sshm/internal/sshexec"
)

// completeHosts offers host aliases for shell completion.
func completeHosts(a *app) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	return func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		if a.configPath == "" {
			a.configPath, _ = sshconfig.DefaultPath()
		}
		cfg, err := a.load()
		if err != nil {
			return nil, cobra.ShellCompDirectiveError
		}
		var out []string
		for _, b := range cfg.Hosts() {
			out = append(out, b.Alias())
		}
		return out, cobra.ShellCompDirectiveNoFileComp
	}
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func newListCmd(a *app) *cobra.Command {
	var (
		tag     string
		favOnly bool
		asJSON  bool
	)
	cmd := &cobra.Command{
		Use:     "list [filter]",
		Aliases: []string{"ls"},
		Short:   "List hosts",
		Example: "  sshm list\n  sshm ls prod\n  sshm list --tag web --json",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			cfg, err := a.load()
			if err != nil {
				return err
			}
			filter := ""
			if len(args) == 1 {
				filter = args[0]
			}
			hosts := []sshconfig.HostInfo{}
			for _, b := range cfg.Hosts() {
				h := b.Info()
				if !h.Matches(filter) || (tag != "" && !b.Meta().HasTag(tag)) || (favOnly && !h.Favorite) {
					continue
				}
				hosts = append(hosts, h)
			}
			sort.SliceStable(hosts, func(i, j int) bool { return hosts[i].Favorite && !hosts[j].Favorite })
			if asJSON {
				return printJSON(hosts)
			}
			if len(hosts) == 0 {
				fmt.Println("No hosts found. Add one with: sshm add <alias> --hostname <host>")
				return nil
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "  ALIAS\tTARGET\tIDENTITY\tTAGS")
			for _, h := range hosts {
				star := " "
				if h.Favorite {
					star = "*"
				}
				id := ""
				if len(h.IdentityFiles) > 0 {
					id = h.IdentityFiles[0]
				}
				fmt.Fprintf(w, "%s %s\t%s\t%s\t%s\n", star, h.Alias, h.Target(), id, strings.Join(h.Tags, ","))
			}
			return w.Flush()
		},
	}
	cmd.Flags().StringVarP(&tag, "tag", "t", "", "only hosts with this tag")
	cmd.Flags().BoolVar(&favOnly, "fav", false, "only favourite hosts")
	cmd.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	return cmd
}

func newShowCmd(a *app) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:               "show <alias>",
		Short:             "Show the configuration of a host",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeHosts(a),
		RunE: func(_ *cobra.Command, args []string) error {
			cfg, err := a.load()
			if err != nil {
				return err
			}
			b, err := cfg.Find(args[0])
			if err != nil {
				return err
			}
			h := b.Info()
			if asJSON {
				return printJSON(h)
			}
			fmt.Printf("Host %s\n", strings.Join(h.Patterns, " "))
			if len(h.Tags) > 0 || h.Favorite {
				fmt.Printf("  # tags: %s  favourite: %v\n", strings.Join(h.Tags, ","), h.Favorite)
			}
			for _, o := range h.Options {
				fmt.Printf("  %s %s\n", o.Key, o.Value)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	return cmd
}

// hostFlags are the editable fields shared by add and edit.
type hostFlags struct {
	hostname, user, port, identity, proxyJump string
	tags                                      []string
	fav                                       bool
	options, unset                            []string
}

func (f *hostFlags) register(cmd *cobra.Command) {
	fl := cmd.Flags()
	fl.StringVarP(&f.hostname, "hostname", "H", "", "real host name or IP (HostName)")
	fl.StringVarP(&f.user, "user", "u", "", "login user (User)")
	fl.StringVarP(&f.port, "port", "p", "", "port (Port)")
	fl.StringVarP(&f.identity, "identity", "i", "", "private key file (IdentityFile)")
	fl.StringVarP(&f.proxyJump, "jump", "J", "", "jump host (ProxyJump)")
	fl.StringSliceVarP(&f.tags, "tags", "t", nil, "comma-separated tags (replaces existing tags)")
	fl.BoolVar(&f.fav, "fav", false, "mark as favourite (--fav=false to unmark)")
	fl.StringArrayVarP(&f.options, "option", "o", nil, "any ssh option as Key=Value (repeatable)")
	fl.StringArrayVar(&f.unset, "unset", nil, "remove an ssh option by name (repeatable)")
}

func (f *hostFlags) apply(cmd *cobra.Command, b *sshconfig.Block) error {
	ch := cmd.Flags().Changed
	if ch("port") && f.port != "" {
		if n, err := strconv.Atoi(f.port); err != nil || n < 1 || n > 65535 {
			return fmt.Errorf("invalid port %q", f.port)
		}
	}
	set := map[string]*string{"hostname": &f.hostname, "user": &f.user, "port": &f.port, "identity": &f.identity, "jump": &f.proxyJump}
	keys := map[string]string{"hostname": "HostName", "user": "User", "port": "Port", "identity": "IdentityFile", "jump": "ProxyJump"}
	for _, name := range []string{"hostname", "user", "port", "identity", "jump"} {
		if ch(name) {
			b.Set(keys[name], *set[name])
		}
	}
	for _, o := range f.options {
		k, v, ok := strings.Cut(o, "=")
		if !ok || strings.TrimSpace(k) == "" {
			return fmt.Errorf("invalid --option %q, expected Key=Value", o)
		}
		if strings.EqualFold(k, "host") || strings.EqualFold(k, "match") {
			return fmt.Errorf("--option cannot set %q", k)
		}
		b.Set(strings.TrimSpace(k), strings.TrimSpace(v))
	}
	for _, k := range f.unset {
		b.Unset(k)
	}
	if ch("tags") || ch("fav") {
		m := b.Meta()
		if ch("tags") {
			m.Tags = f.tags
		}
		if ch("fav") {
			m.Favorite = f.fav
		}
		b.SetMeta(m)
	}
	return nil
}

func newAddCmd(a *app) *cobra.Command {
	f := &hostFlags{}
	cmd := &cobra.Command{
		Use:   "add <alias>",
		Short: "Add a new host",
		Example: `  sshm add web1 -H 192.168.1.10 -u admin
  sshm add db --hostname db.example.com --port 2222 --identity ~/.ssh/id_ed25519 --tags prod,db
  sshm add internal -H 10.0.0.5 -J bastion -o ServerAliveInterval=30`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := a.load()
			if err != nil {
				return err
			}
			b, err := cfg.Add(args[0])
			if err != nil {
				return err
			}
			if err := f.apply(cmd, b); err != nil {
				return err
			}
			if err := a.save(cfg); err != nil {
				return err
			}
			fmt.Printf("Added host %q (%s)\n", args[0], b.Info().Target())
			return nil
		},
	}
	f.register(cmd)
	return cmd
}

func newEditCmd(a *app) *cobra.Command {
	f := &hostFlags{}
	var rename string
	cmd := &cobra.Command{
		Use:   "edit <alias>",
		Short: "Change options of an existing host",
		Long:  "Change options of an existing host. Only the flags you pass are modified; pass an empty value (e.g. --user \"\") to remove an option.",
		Example: `  sshm edit web1 --user root --port 2222
  sshm edit web1 --rename web-prod --tags prod,web --fav
  sshm edit web1 --unset ProxyJump`,
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeHosts(a),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := a.load()
			if err != nil {
				return err
			}
			b, err := cfg.Find(args[0])
			if err != nil {
				return err
			}
			if err := f.apply(cmd, b); err != nil {
				return err
			}
			name := args[0]
			if rename != "" {
				if err := cfg.Rename(args[0], rename); err != nil {
					return err
				}
				name = rename
			}
			if err := a.save(cfg); err != nil {
				return err
			}
			fmt.Printf("Updated host %q\n", name)
			return nil
		},
	}
	f.register(cmd)
	cmd.Flags().StringVar(&rename, "rename", "", "new alias for the host")
	return cmd
}

func newRemoveCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:               "rm <alias>...",
		Aliases:           []string{"remove", "delete"},
		Short:             "Remove hosts (a backup of the config is kept)",
		Args:              cobra.MinimumNArgs(1),
		ValidArgsFunction: completeHosts(a),
		RunE: func(_ *cobra.Command, args []string) error {
			cfg, err := a.load()
			if err != nil {
				return err
			}
			for _, alias := range args {
				if err := cfg.Remove(alias); err != nil {
					return err
				}
			}
			if err := a.save(cfg); err != nil {
				return err
			}
			fmt.Printf("Removed %s. Undo with: sshm backup restore\n", strings.Join(args, ", "))
			return nil
		},
	}
}

func newCopyCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:               "cp <alias> <new-alias>",
		Aliases:           []string{"copy", "duplicate"},
		Short:             "Duplicate a host under a new alias",
		Args:              cobra.ExactArgs(2),
		ValidArgsFunction: completeHosts(a),
		RunE: func(_ *cobra.Command, args []string) error {
			cfg, err := a.load()
			if err != nil {
				return err
			}
			if _, err := cfg.Duplicate(args[0], args[1]); err != nil {
				return err
			}
			if err := a.save(cfg); err != nil {
				return err
			}
			fmt.Printf("Copied %q to %q\n", args[0], args[1])
			return nil
		},
	}
}

func newConnectCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     "connect <alias> [-- remote command]",
		Aliases: []string{"c", "ssh"},
		Short:   "Open an SSH session to a host",
		Example: `  sshm connect web1
  sshm c web1 -- uptime`,
		Args:              cobra.MinimumNArgs(1),
		ValidArgsFunction: completeHosts(a),
		RunE: func(_ *cobra.Command, args []string) error {
			cmd, err := sshexec.Connect(a.sshConfigFlag(), args[0], args[1:]...)
			if err != nil {
				return err
			}
			return sshexec.Attach(cmd).Run()
		},
	}
}
