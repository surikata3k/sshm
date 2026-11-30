# How sshm edits your config

sshm edits the standard OpenSSH client config. You can keep editing the file by hand,
and use `ssh`, `scp`, VS Code Remote-SSH and other tools as before.

## Formatting is preserved

sshm keeps the file exactly as it is, apart from the lines you change:

- comments, blank lines, indentation, `Key=Value` syntax and Windows (CRLF) line endings
  are kept;
- a changed option is updated in place, keeping its indentation;
- new options are added after the last option of the host;
- new hosts are inserted before a trailing `Host *` block, so global defaults still apply.

## Tags and favourites

ssh has no notion of tags, so sshm stores them in a **comment** inside the host block,
which ssh ignores:

```ssh-config
Host web1
    #sshm tags=prod,web fav
    HostName 10.0.0.10
    User admin
```

You can edit this line by hand too.

## Backups

Before every change, the previous version is saved next to the config as
`config.sshm-YYYYMMDD-HHMMSS.mmm.bak`. The last 10 backups are kept.

```powershell
sshm backup ls
sshm backup restore      # undo the last change
```

Changes are written atomically (to a temporary file, then renamed), so the config is
never left half-written.

## What sshm does not change

- `Match` blocks and wildcard hosts (`Host *`, `Host *.corp`) are kept but not listed.
- Files pulled in with `Include` are not edited; only the main file is.
