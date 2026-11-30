# Contributing

## Workflow

1. Create a branch and open a pull request against `main`.
2. CI runs tests on Windows and Linux, `golangci-lint`, and a GoReleaser dry run
   (the built zips are attached to the run as the `sshm-snapshot` artifact).
3. The PR title must follow [Conventional Commits](https://www.conventionalcommits.org/),
   because PRs are **squash-merged** and the title becomes the commit message:

   | Prefix | Effect on the next version |
   | --- | --- |
   | `fix: …` | patch (0.1.0 → 0.1.1) |
   | `feat: …` | minor (0.1.0 → 0.2.0) |
   | `feat!: …` or `BREAKING CHANGE:` in the body | major (after 1.0) |
   | `docs:`, `ci:`, `chore:`, `refactor:`, `test:` | no release on their own |

## Releases (automatic)

- On every merge to `main`, **release-please** updates a PR called
  *"chore(main): release x.y.z"* with the new version and `CHANGELOG.md`.
- **Merging that PR** creates the `vX.Y.Z` tag and the GitHub release; **GoReleaser**
  then builds `sshm.exe` for Windows amd64/arm64, uploads the zips and checksums,
  and a build provenance attestation is published.
- The website is rebuilt on every docs change and on every release.

To force a specific version (e.g. the first stable release), add this footer to a commit
message (or the squash-merge description):

```
Release-As: 1.0.0
```

## Local development

```powershell
go test ./...
go run . --config .\testdata\config      # never touches your real ~/.ssh/config
golangci-lint run
goreleaser release --snapshot --clean    # local release dry run
```

Website preview:

```powershell
pip install -r docs/requirements.txt
mkdocs serve
```
