<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner-dark.svg">
    <img src="assets/banner-light.svg" alt="David" width="582">
  </picture>
</p>

<p align="center">
  <b>Paste a link. Keep the song.</b><br>
  A music downloader for your terminal that needs no manual.
</p>

<p align="center">
  <a href="https://github.com/ikerbrandao/David/actions/workflows/ci.yml"><img src="https://github.com/ikerbrandao/David/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/ikerbrandao/David/releases/latest"><img src="https://img.shields.io/github/v/release/ikerbrandao/David?color=DB8F0A&label=release" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-1F3A7A" alt="MIT license"></a>
</p>

<p align="center">
  <b>English</b> &nbsp; <a href="README.pt-BR.md">Português</a>
</p>

<p align="center">
  <img src="assets/tour.gif" alt="Typing david, pasting a link, choosing MP3, watching the song download, and opening the settings with a slash" width="860">
</p>

Download sites bury the button under ads and redirects, and half of the time there is no song at the end. Behind most of them is [yt-dlp](https://github.com/yt-dlp/yt-dlp), a superb program with several hundred options.

David puts a face on it. You type `david`, paste a link and press enter.

## Install

**Windows.** Open PowerShell and run:

```powershell
irm https://raw.githubusercontent.com/ikerbrandao/David/main/install.ps1 | iex
```

Then type `david`, in PowerShell or in cmd. `DAVID` and `David` work just as well. That is the whole setup: the installer also brings yt-dlp, ffmpeg and Deno, about 150 MB, so David opens ready to go. It keeps them up to date from then on.

**macOS and Linux.** With [Homebrew](https://brew.sh):

```sh
brew tap ikerbrandao/david https://github.com/ikerbrandao/David
brew install ikerbrandao/david/david
```

It brings ffmpeg along, and David gets the rest the first time you open it. `brew upgrade david` updates it.

<details>
<summary>Scoop, without Homebrew, and building from source</summary>

<br>

With [Scoop](https://scoop.sh) on Windows, where `scoop update david` updates it:

```powershell
scoop bucket add david https://github.com/ikerbrandao/David
scoop install david
```

On Linux and macOS without Homebrew, install ffmpeg with your package manager, such as `sudo apt install ffmpeg`. Then get David from the [latest release](https://github.com/ikerbrandao/David/releases/latest) and put it into a folder of yours that is in your PATH, such as `~/.local/bin`, or build it with [Go](https://go.dev/dl/):

```sh
go install github.com/ikerbrandao/David/cmd/david@latest
```

Linux tells `DAVID` from `david`. The first time you open it, David puts links next to itself, so that it answers to both and to every other mix of capitals.

</details>

<details>
<summary>Uninstall</summary>

<br>

```powershell
Remove-Item -Recurse "$env:LOCALAPPDATA\Programs\David", "$env:LOCALAPPDATA\David", "$env:APPDATA\David"
```

Your music stays where it is. The folder also remains listed in your PATH, which does no harm.

If you installed it with Scoop or Homebrew: `scoop uninstall david` or `brew uninstall david`.

</details>

## Use

1. **Paste.** A song, an album or a public playlist. Enter looks for it. If you already copied a link, the first enter pastes it.
2. **Choose.** Music or video, format, quality and folder, with the arrow keys. Your choices are remembered.
3. **Download.** Songs go to `Music\David` and videos to `Videos\David`, unless you pick other folders. Playlists get a folder of their own.

There is nothing else to learn. The keys that work are always at the bottom of the screen, everything can be clicked too, and `david <link>` skips the first step.

Type `/` on the first screen for the rest:

| Command | What it does |
|---|---|
| `/settings` | The folders for songs and videos, and the language |
| `/help` | Lists the commands |
| `/update` | Looks for a new version and shows what changed, whenever you want |

### Playlists

<img src="assets/playlist.png" alt="A playlist downloading, three tracks at a time" width="49%"> <img src="assets/tracks.png" alt="Choosing which tracks of a playlist to download" width="49%">

Three tracks download at a time, numbered in order. Leave out the ones you do not want, and if some fail, one key tries just those again. If the site has had enough, David stops asking, and the same key goes on later.

**Did the playlist grow?** Paste the same link. David sees what is in the folder already and downloads only the new songs, also when they were moved around or you downloaded the others with an older version. The songs you have keep their numbers, and the new ones follow.

## What you get

| Format | Good for |
|---|---|
| **MP3** 320 kbps | Any device: car stereo, phone, TV |
| **M4A** | The original sound of the site, usually without converting it. The fastest |
| **Opus** | The best quality YouTube offers, in a small file |
| **FLAC** | Editing. It does not make the source sound better |
| **MP4** video | The best size on offer, or 1080p, 720p and 480p |

Songs come with title, artist and a square cover, so they look right in your player. Those of a playlist also carry its name and their number, which keeps them together and in order.

A note on quality: YouTube streams sound at roughly 130 to 160 kbps. An MP3 at 320 keeps what is there; no program can add what is not.

### Lyrics

Turn on **Lyrics** and David saves synced ones next to the song, as an `.lrc` file with the same name. Players such as MusicBee, Poweramp and Musicolet follow the singing line by line. They come from [LRCLIB](https://lrclib.net), a free collection that has most known songs but not all of them. David only takes lyrics whose recording is as long as yours, so they do not run ahead.

### Names

"Scott Joplin - Maple Leaf Rag (Official Video) [4K]" is saved as *Maple Leaf Rag* by *Scott Joplin*. David removes the advertising and keeps what matters, such as "(Live)" or "(Remix)". If it gets something wrong, or you know the album, correct it before you download: choose **Name**, or press `e` on a track of a playlist.

## Why it feels good

- **No commands to remember.** One word opens it, and enter, esc and the arrow keys do the rest.
- **Quick.** A single 10 MB program written in Go, on screen in a blink. Looking up a song and downloading it share the work.
- **Clean folders.** Unfinished files stay out of sight and are gone if you cancel halfway. No song ever replaces another one that happens to have the same name.
- **Errors that help.** "This is blocked in your country. Look for another version of the song." and not forty lines of Python.
- **At home in your terminal.** A pixel-art logo, the album art in a frame, progress in the taskbar, and colors that follow a light or dark background. In the old console it falls back to simpler symbols.
- **Always current, never pushy.** When there is a new version, the first screen says so in one line. A key shows what changed, enter updates, and David opens again by itself. "Not now" means a week of silence about that version, and `/update` brings the page back.
- **English and Portuguese,** chosen from the language of your system, or by you in `/settings`.
- **Private.** No sign-up, no telemetry. The clipboard is read only to offer a link, and never leaves your computer, and neither does the list of what you downloaded, which is how David recognizes a song. The login of your browser is used only if you allow it, site by site, and one key turns that off again. If you turn on lyrics, LRCLIB is asked for the title and the artist of each song.

## Questions

<details>
<summary><b>Which sites work?</b></summary>
<br>

YouTube, YouTube Music, SoundCloud, Bandcamp and [many more](https://github.com/yt-dlp/yt-dlp/blob/master/supportedsites.md). Spotify, Deezer, Apple Music, Tidal and Amazon Music encrypt their songs, so they do not.

</details>

<details>
<summary><b>It says the site suspects I am a robot</b></summary>
<br>

YouTube does that to networks with a lot of traffic, VPNs above all. Turn the VPN off or wait a few minutes.

If it insists, sign in to YouTube in Firefox. David then offers to use that account, and does so only on YouTube and for links that do not work without one. This also opens age-restricted videos and your private playlists. It has to be Firefox: on Windows, Chrome and Edge lock their logins away from other programs. Go easy on it, since YouTube may suspend an account that downloads a lot.

</details>

<details>
<summary><b>The album art looks like big pixels</b></summary>
<br>

The logo is supposed to look like that, but not the album art. Your terminal does not support images. [Windows Terminal](https://aka.ms/terminal) 1.22 or newer does.

</details>

<details>
<summary><b>How do I select text outside of the text box?</b></summary>
<br>

Hold shift while you drag. Without shift, the mouse selects only inside the text box, so a stray drag does not paint the whole screen.

</details>

<details>
<summary><b>Can I turn the animations off, or change the language?</b></summary>
<br>

The language is in `/settings`. Until you choose one there, David follows your system, or the environment variable `DAVID_LANG=en` or `DAVID_LANG=pt`. To stop the animations, set `DAVID_STILL=1`. With `DAVID_NO_UPDATE=1`, David does not ask GitHub for new versions, which it otherwise does when it opens and while it stays open, about every 15 minutes.

</details>

<details>
<summary><b>I had Apolo. Where did it go?</b></summary>
<br>

David is Apolo with a new name, since version 1.7. Apolo updates itself to it like to any other version, or with `scoop update apolo` or `brew upgrade`. Your settings and the list of what you downloaded come along, new songs keep going to the folder you had, and typing `apolo` still opens it.

If you uninstall it, the program may still be in `%LOCALAPPDATA%\Programs\Apolo`.

</details>

<details>
<summary><b>Where does David keep its things?</b></summary>
<br>

The tools are in `%LOCALAPPDATA%\David` and the settings in `%APPDATA%\David`. The tools come from the official releases of each project, and every download is checked against its published SHA-256 sum. New versions of yt-dlp arrive as soon as they are out, and ffmpeg and Deno are renewed once a month. David updates itself only to releases that GitHub has locked, so that nobody can swap their files.

</details>

## Contributing

Bug reports, ideas and translations are welcome. [CONTRIBUTING.md](CONTRIBUTING.md) explains how the code is organized; adding a language takes a single file. Looking for a place to start? These are [good first issues](https://github.com/ikerbrandao/David/labels/good%20first%20issue). Questions go to the [discussions](https://github.com/ikerbrandao/David/discussions).

If David saved you from one more fake download button, a star helps other people find it.

## Fair use

Download what you have the right to: your own work, music in the public domain or under a free license, and whatever the law where you live and the terms of the site allow. Artists live from their music, so support the ones you love.

## Thanks

To [yt-dlp](https://github.com/yt-dlp/yt-dlp) and [FFmpeg](https://ffmpeg.org), which do the heavy lifting, to [Deno](https://deno.com), and to [Bubble Tea](https://github.com/charmbracelet/bubbletea) for the terminal. David is released under the [MIT license](LICENSE).
