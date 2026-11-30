# Development

sshm is written in Go with [Cobra](https://github.com/spf13/cobra) (CLI) and
[Bubble Tea](https://github.com/charmbracelet/bubbletea) (interactive UI).

```text
main.go
internal/
  sshconfig/  format-preserving ssh_config parser, metadata, backups
  keys/       list, generate and install keys
  sshexec/    locate and run the OpenSSH client
  cli/        commands
  tui/        interactive UI
docs/         this website (MkDocs Material)
```

## Run and test

```powershell
go test ./...
go run . --config .\testdata\config     # never touches your real ~/.ssh/config
golangci-lint run
```

## Automation

Everything after `git push` is automated with GitHub Actions:

```mermaid
flowchart LR
  PR[Pull request] -->|CI: tests, lint,<br>release dry run| main
  main -->|release-please| RPR[Release PR<br>version + CHANGELOG]
  RPR -->|merge| Tag[vX.Y.Z tag +<br>GitHub release]
  Tag -->|GoReleaser| Zips[Windows zips,<br>checksums, attestation]
  main -->|docs changed| Site[GitHub Pages]
  Tag --> Site
```

| Workflow | Trigger | What it does |
| --- | --- | --- |
| `ci.yml` | push, PR | Tests on Windows and Linux, `golangci-lint`, GoReleaser snapshot (downloadable test build). |
| `pr-title.yml` | PR | Checks the PR title follows Conventional Commits. |
| `release.yml` | push to `main` | release-please keeps the release PR updated; merging it tags and runs GoReleaser. |
| `pages.yml` | docs change, release | Builds this site and deploys it to GitHub Pages. |
| Dependabot | weekly | Updates Go modules, Actions and docs dependencies. |

## Commit messages

PRs are squash-merged, so the **PR title** becomes the commit and decides the next version:

| Title | Release |
| --- | --- |
| `fix: handle CRLF files` | patch |
| `feat: add port forwarding editor` | minor |
| `feat!: change config flag` | major (after 1.0) |
| `docs: …`, `ci: …`, `chore: …` | none |

To force a version, add `Release-As: 1.0.0` to the commit body.
