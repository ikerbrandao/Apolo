# Contributing

Thank you for helping. Issues and pull requests are welcome in English or Portuguese, and the [code of conduct](CODE_OF_CONDUCT.md) is short.

New here? Pick a [good first issue](https://github.com/ikerbrandao/Apolo/labels/good%20first%20issue) and say in a comment that you are on it. Questions are welcome in the [discussions](https://github.com/ikerbrandao/Apolo/discussions).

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
| `internal/sign` | Signs the releases. Not a part of the program |
| `internal/lyrics` | Finds synced lyrics that fit the recording |
| `internal/i18n` | Every word on screen |
| `internal/platform`, `internal/settings`, `internal/history` | Folders, language, remembered choices and songs |

## Add a language

Copy `internal/i18n/en.go`, translate it and add one line to `Languages` in `internal/i18n/i18n.go`. The tests tell you if a text is missing or too long for the screen. Leave `NewsTitle` as it is in English: the release notes exist only in English and Portuguese.

`APOLO_LANG=es go run ./cmd/apolo` shows Apolo in your language, here Spanish. In PowerShell, run `$env:APOLO_LANG = 'es'` first. A language chosen in `/settings` wins over it.

## What fits Apolo

Apolo is for people who do not want to read documentation, so a new option has to earn its place on screen. If something can be decided well without asking, it should be. When in doubt, open an issue first.

## Releases

Write the release on GitHub and save it as a **draft**, then push its tag, such as `v1.2.0`. The programs for every platform are built, signed and attached to it, the release is published, and [Scoop](bucket/apolo.json) and [Homebrew](Formula/apolo.rb) are pointed at them. Without a draft, a tag alone makes a release with notes from GitHub.

The files of a published release are never replaced. If something is wrong with them, make a new version.

Apolo shows the release notes before it updates itself. Give them one list per language, under these headings, and keep every item short:

```markdown
### What's new

- One thing that got better

### Novidades

- Uma coisa que melhorou
```

### The signing key

Apolo installs a new version of itself only if the checksums of the release are signed with a key it knows. As long as [`release.pub`](internal/tools/release.pub) has no key, it checks the sums alone. To start signing, or to change the key:

```sh
go run ./internal/sign new apolo.key
cat apolo.key | gh secret set APOLO_SIGNING_KEY
```

Commit `release.pub`, keep `apolo.key` somewhere safe that is not GitHub, and delete it here. **Without it, no Apolo out there can update itself anymore.**

Before a second key takes over, publish a version signed with the old one that knows both. Remove the old line from `release.pub` only later, because those who skipped that version would be left behind.

Also switch on [immutable releases](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases) in the settings of the repository, so that not even a stolen password can change a release. From then on a release has to start as a draft, or as a tag alone.
