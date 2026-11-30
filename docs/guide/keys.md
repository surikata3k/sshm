# SSH keys

sshm works with the key pairs in your `~/.ssh` folder (`%USERPROFILE%\.ssh` on Windows).

## List keys

```powershell
sshm keys ls
```

```text
NAME        TYPE             FINGERPRINT                                         COMMENT
id_ed25519  ssh-ed25519 256  SHA256:hakKTzmDu5owHgOoKdlP1oFwioZLQS4zZBNfSMRglEQ  me@laptop
```

Keys are detected by their `.pub` file. A key whose private file is missing is marked
*(public only)*.

## Generate a key

```powershell
sshm keys gen                       # ed25519 key at ~/.ssh/id_ed25519
sshm keys gen work -C "me@work"     # ~/.ssh/work
sshm keys gen legacy --type rsa     # 4096-bit RSA, for old servers
sshm keys gen ci --no-passphrase    # no passphrase (e.g. automation)
```

`ssh-keygen` is used under the hood, so it asks for a passphrase unless you pass
`--no-passphrase`. sshm never overwrites an existing key.

!!! tip "One key per host"
    `--for <alias>` sets the new key as the host's `IdentityFile` and adds
    `IdentitiesOnly yes`, so ssh offers only that key to that server:

    ```powershell
    sshm keys gen web1_key --for web1
    ```

## Install a key on a server

Windows does not include `ssh-copy-id`. sshm does the same thing:

```powershell
sshm keys copy web1_key web1
```

It connects to the host (you type the server password one last time) and appends the
public key to `~/.ssh/authorized_keys`, creating the folder with the right permissions
if needed. A key that is already installed is not added twice.

This works with Linux, macOS and BSD servers (any server with a POSIX shell).
