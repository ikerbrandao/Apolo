# Contributing

Thank you for helping. Issues and pull requests are welcome in English or Portuguese.

## Run it

You need [Go](https://go.dev/dl/) and nothing else on Windows. On Linux and macOS, install ffmpeg too.

```sh
go run ./cmd/apolo
go test ./...
```

The end-to-end tests download the real yt-dlp, ffmpeg and Deno, open Apolo in a terminal and turn links into files. The songs come from a local server.

```sh
go test -tags e2e ./internal/e2e
```

## Where things are

| Folder | What it does |
|---|---|
| `cmd/apolo` | Entry point, kept as small as possible |
| `internal/ui` | The screens. One file for each |
| `internal/art` | The record, the letters, the cover frame and the progress bar, all drawn by the program |
| `internal/engine` | Links, lookups, downloads and what their errors mean. The only place that knows yt-dlp's options |
| `internal/tools` | Installs and updates yt-dlp, ffmpeg and Deno, and Apolo itself |
| `internal/lyrics` | Finds synced lyrics that fit the recording |
| `internal/i18n` | Every word on screen |
| `internal/platform`, `internal/settings`, `internal/history` | Folders, language, remembered choices and songs |

## Add a language

Copy `internal/i18n/en.go`, translate it and add one line to `Languages` in `internal/i18n/i18n.go`. The tests tell you if a text is missing or too long for the screen.

## What fits Apolo

Apolo is for people who do not want to read documentation, so a new option has to earn its place on screen. If something can be decided well without asking, it should be. When in doubt, open an issue first.

## Releases

Push a tag such as `v1.2.0`, or create a release with that tag on GitHub. Either way, the programs for every platform are built and attached to it.

Apolo shows the release notes before it updates itself. Give them one list per language, under these headings, and keep every item short:

```markdown
### What's new

- One thing that got better

### Novidades

- Uma coisa que melhorou
```
