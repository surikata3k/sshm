---
hide:
  - navigation
  - toc
---

<div class="hero" markdown>

# sshm

<p class="tagline">Manage your <code>~/.ssh/config</code> hosts, SSH keys and connections, from the command line or an interactive terminal UI.</p>

[:material-download: Download for Windows](https://github.com/surikata3k/sshm/releases/latest){ .md-button .md-button--primary }
[:material-book-open-variant: Get started](install.md){ .md-button }

<div class="terminal" markdown>

```text
sshm · C:\Users\me\.ssh\config

  ★ bastion
    ops@bastion.example.com  #infra
  > web1
    admin@10.0.0.10  #prod #web
    db
    postgres@10.0.0.20:2222  #db #prod

  enter connect · a add · e edit · d delete · / search · ? help
```

</div>
</div>

<div class="grid cards" markdown>

-   :material-file-document-edit-outline:{ .lg .middle } **Safe editing**

    ---

    Comments, blank lines and formatting are preserved. Only the lines you change are
    rewritten, and a backup is saved before every change.

    [:octicons-arrow-right-24: How it works](guide/config.md)

-   :material-lightning-bolt:{ .lg .middle } **Quick connect**

    ---

    Search, pick a host and press ++enter++. Favourites and tags keep long lists tidy.

    [:octicons-arrow-right-24: Interactive UI](guide/tui.md)

-   :material-key-variant:{ .lg .middle } **Key management**

    ---

    List keys with fingerprints, generate new ones and install them on servers:
    an `ssh-copy-id` for Windows.

    [:octicons-arrow-right-24: SSH keys](guide/keys.md)

-   :material-console:{ .lg .middle } **Scriptable CLI**

    ---

    Every action is also a command, with JSON output for scripts and shell completion.

    [:octicons-arrow-right-24: Command line](guide/cli.md)

</div>
