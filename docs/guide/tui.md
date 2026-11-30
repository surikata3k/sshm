# Interactive UI

Run `sshm` with no arguments to open the interactive interface.

```powershell
sshm
sshm --config .\other_config   # edit a different file
```

## Host list

Favourites (★) are shown first. Each row shows the target (`user@hostname:port`) and the
host's tags.

| Key | Action |
| --- | --- |
| ++enter++ | Connect to the selected host. sshm hands the terminal to `ssh`; when the session ends you are back in the list. |
| ++slash++ | Search by alias, host name, user or tag. ++esc++ clears the search. |
| ++a++ | Add a host. |
| ++e++ | Edit the selected host. |
| ++c++ | Copy (duplicate) the selected host under a new alias. |
| ++d++ | Delete the selected host (asks for confirmation). |
| ++f++ | Toggle favourite. |
| ++shift+k++ | Open the SSH keys view. |
| ++question++ | Show all key bindings. |
| ++q++ | Quit. |

## Add / edit form

The form edits the most common options: **Alias**, **HostName**, **User**, **Port**,
**IdentityFile**, **ProxyJump** and **Tags** (comma-separated).

- ++tab++ / ++arrow-down++ next field, ++shift+tab++ / ++arrow-up++ previous field.
- ++enter++ on the last field or ++ctrl+s++ anywhere saves.
- ++esc++ cancels.
- Leaving a field empty removes that option from the host.

Any other options of the host (for example `LocalForward` or `ServerAliveInterval`) are kept
untouched. Use the [command line](cli.md) (`sshm edit <alias> -o Key=Value`) to change them.

## SSH keys view

Press ++shift+k++ from the host list.

| Key | Action |
| --- | --- |
| ++arrow-up++ ++arrow-down++ | Select a key. |
| ++c++ / ++enter++ | Install the selected public key on a server (asks for the host alias; defaults to the host selected in the list). |
| ++g++ | Generate a new ed25519 key with `ssh-keygen` (it asks for the file name and passphrase). |
| ++esc++ | Back to the host list. |
