# Command line

All commands accept `--config` / `-F <file>` to work on a file other than `~/.ssh/config`.
Run `sshm help <command>` for the full list of flags.

## Hosts

### `sshm list` (`ls`)

```powershell
sshm ls                 # all hosts, favourites first
sshm ls prod            # filter by alias, host name, user or tag
sshm ls --tag web       # only hosts with a tag
sshm ls --fav           # only favourites
sshm ls --json          # machine-readable output
```

Wildcard blocks such as `Host *` or `Host *.corp` are not listed (you cannot connect to them),
but they are kept in the file.

### `sshm show <alias>`

Prints every option of a host. `--json` is available.

### `sshm add <alias>`

```powershell
sshm add web1 -H 192.168.1.10 -u admin
sshm add db --hostname db.example.com --port 2222 --identity ~/.ssh/id_ed25519 --tags prod,db --fav
sshm add internal -H 10.0.0.5 -J bastion -o ServerAliveInterval=30 -o ForwardAgent=yes
```

| Flag | ssh option |
| --- | --- |
| `-H, --hostname` | `HostName` |
| `-u, --user` | `User` |
| `-p, --port` | `Port` |
| `-i, --identity` | `IdentityFile` |
| `-J, --jump` | `ProxyJump` |
| `-o, --option Key=Value` | any option (repeatable) |
| `-t, --tags a,b` | sshm tags |
| `--fav` | sshm favourite |

New hosts are inserted **before** a trailing `Host *` block, so your global defaults still
apply to them.

### `sshm edit <alias>`

Takes the same flags as `add`, and only the flags you pass are changed.

```powershell
sshm edit web1 --user root --port 2222
sshm edit web1 --user ""             # an empty value removes the option
sshm edit web1 --unset ProxyJump     # same, for any option
sshm edit web1 --rename web-prod --tags prod,web --fav
sshm edit web1 --fav=false
```

### `sshm cp <alias> <new-alias>`

Duplicates a host with all its options and tags.

### `sshm rm <alias>...`

Removes one or more hosts. Undo with `sshm backup restore`.

## Connect

```powershell
sshm connect web1        # or: sshm c web1
sshm c web1 -- uptime    # run a remote command
```

sshm runs the standard `ssh` client, so everything in your config (ProxyJump, agent,
forwards...) works exactly as with `ssh web1`. The exit code of `ssh` is returned.

## Keys

```powershell
sshm keys ls
sshm keys gen                          # ~/.ssh/id_ed25519
sshm keys gen github -C "me@laptop"
sshm keys gen web1_key --for web1      # and set it as IdentityFile of web1
sshm keys copy web1_key web1           # install the public key on the server
```

See [SSH keys](keys.md).

## Backups

```powershell
sshm backup ls            # newest first
sshm backup restore       # restore the newest backup
sshm backup restore 3     # restore backup number 3
```

## Shell completion

```powershell
sshm completion powershell | Out-String | Invoke-Expression
```
