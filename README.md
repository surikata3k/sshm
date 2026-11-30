# sshm

[![CI](https://github.com/surikata3k/sshm/actions/workflows/ci.yml/badge.svg)](https://github.com/surikata3k/sshm/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/surikata3k/sshm?sort=semver)](https://github.com/surikata3k/sshm/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**sshm** manages the hosts in your `~/.ssh/config`, your SSH keys and your connections,
from the command line or from an interactive terminal UI.

- **Safe editing** – comments, blank lines and formatting are preserved; only the lines you
  change are rewritten, and a backup is saved before every change.
- **Quick connect** – pick a host, press <kbd>Enter</kbd>. Favourites and tags keep long lists tidy.
- **Key management** – list keys with fingerprints, generate new ones, install them on servers
  (an `ssh-copy-id` for Windows).
- **100 % OpenSSH compatible** – sshm just edits the standard config file and runs the
  standard `ssh` client.

📖 **Documentation:** <https://surikata3k.github.io/sshm/>

## Install

Requires Windows 10/11 with the OpenSSH client (installed by default on current versions).

1. Download `sshm_<version>_windows_amd64.zip` (or `arm64`) from the
   [latest release](https://github.com/surikata3k/sshm/releases/latest).
2. Extract `sshm.exe` to a folder in your `PATH`.

Or with Go:

```powershell
go install github.com/surikata3k/sshm@latest
```

## Usage

```powershell
sshm                       # open the interactive UI
sshm add web1 -H 192.168.1.10 -u admin --tags prod,web
sshm ls                    # list hosts (sshm ls prod  to filter)
sshm c web1                # connect
sshm edit web1 --port 2222 --fav
sshm keys gen web1_key --for web1
sshm keys copy web1_key web1
sshm backup restore        # undo the last change
```

Run `sshm help <command>` for all options.

### Interactive UI keys

| Key | Action | Key | Action |
| --- | --- | --- | --- |
| <kbd>Enter</kbd> | connect | <kbd>/</kbd> | search |
| <kbd>a</kbd> | add host | <kbd>e</kbd> | edit host |
| <kbd>c</kbd> | copy host | <kbd>d</kbd> | delete host |
| <kbd>f</kbd> | toggle favourite | <kbd>K</kbd> | SSH keys |
| <kbd>?</kbd> | help | <kbd>q</kbd> | quit |

## Development

```powershell
go test ./...
go run . --config .\testdata\config
```

Commits and PR titles follow [Conventional Commits](https://www.conventionalcommits.org/)
(`feat:`, `fix:`, `docs:` …). Releases are fully automated: see
[CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE)
