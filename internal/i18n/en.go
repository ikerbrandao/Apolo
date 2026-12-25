package i18n

import (
	"fmt"

	"github.com/ikerbrandao/Apolo/internal/engine"
)

var english = Text{
	Itself:      "English",
	Tagline:     "Paste a link. Keep the song.",
	Placeholder: "Paste the link of a song or playlist here",
	ClipHint:    "paste the link you copied",

	Search:    "Search",
	SearchHow: "enter, and Apolo looks for the song",

	Leave:     "Close Apolo?",
	LeaveBusy: "What is in progress will be canceled.",
	LeaveYes:  "Close",
	LeaveNo:   "Stay",

	Commands: [3]Command{
		{"/settings", "folders and language"},
		{"/help", "list the commands"},
		{"/update", "look for a new version and see what changed"},
	},
	CommandsHere: "Commands",
	NoCommand: Message{
		"There is no such command.",
		"Type / to see the ones there are.",
	},

	Settings: "Settings",
	Songs:    "Folder for songs",
	Videos:   "Folder for videos",
	Language: "Language",

	Looking:      "Looking for the song",
	LookingList:  "Reading the playlist",
	Preparing:    "Getting Apolo ready",
	PreparingWhy: "Only the first time.",
	InstallLater: Message{
		"A part of Apolo could not be downloaded.",
		"It gets what is missing when you open it.",
	},
	PreparingFailed: Message{
		"Apolo could not download its tools.",
		"Check your internet connection and paste the link again.",
	},
	NoFFmpeg: func(command string) Message {
		return Message{"This computer does not have ffmpeg.", "Install it with: " + command}
	},
	NoLink: Message{
		"That does not look like a link.",
		"Copy the address of the song from your browser and paste it here.",
	},
	ManyLinks: Message{
		"There is more than one link here.",
		"Paste one at a time. The link of a playlist brings all of its songs.",
	},
	Protected: func(service string) Message {
		return Message{
			service + " encrypts its songs, so they cannot be downloaded.",
			"Find the same song on YouTube and paste that link.",
		}
	},

	AskTitle: "This song is part of a playlist. What do you want to download?",
	AskSong:  "Just the song",
	AskList:  "The whole playlist",

	Kind:    "Get",
	Format:  "Format",
	Quality: "Quality",
	Folder:  "Folder",
	Tracks:  "Tracks",
	Music:   "Music",
	Video:   "Video",
	Best:    "Best",
	About: map[string]string{
		engine.MP3:  "320 kbps. Plays on any device.",
		engine.M4A:  "Original sound and fastest download.",
		engine.Opus: "The best quality in a small file.",
		engine.FLAC: "For editing. No better than the source.",
	},
	AboutVideo: "MP4 with picture and sound.",
	Picked:     func(n, total int) string { return fmt.Sprintf("%d of %d", n, total) },
	Hidden: func(n int) string {
		return plural(n, "unavailable track was left out", "unavailable tracks were left out")
	},
	Download: func(n int, video bool) string {
		if video {
			if n == 1 {
				return "Download video"
			}
			return fmt.Sprintf("Download %d videos", n)
		}
		if n == 1 {
			return "Download song"
		}
		return fmt.Sprintf("Download %d songs", n)
	},
	Count:    func(n int) string { return plural(n, "track", "tracks") },
	Untitled: "Untitled",

	Owned: func(n, total int) string {
		switch {
		case total == 1:
			return "Already in this folder"
		case n == total:
			return "All of them are in the folder already"
		}
		return plural(n, "is in the folder already", "are in the folder already")
	},
	Again:      "Download again",
	OpenFolder: "Open the folder",

	Lyrics:      "Lyrics",
	No:          "No",
	Yes:         "Yes",
	AboutLyrics: "synced (lrclib.net)",
	WithLyrics: func(n, total int) string {
		switch {
		case total == 1 && n == 1:
			return "With synced lyrics"
		case n == 0:
			return "No synced lyrics found"
		}
		return fmt.Sprintf("%d of %d with synced lyrics", n, total)
	},

	Name:     "Name",
	FixTags:  "Correct the details of the song",
	File:     "File",
	OnSite:   "On the site",
	TagNames: [3]string{"Title", "Artist", "Album"},
	NoArtist: "no artist",
	Optional: "optional",
	FromSite: "from the site, or the playlist",

	SaveHere:      "Save here",
	Computer:      "Where to save",
	NewFolder:     "New folder",
	NewFolderName: "Folder name",
	FolderError:   "This folder could not be opened.",
	Places: map[string]string{
		"now":   "Current folder",
		"music": "Music", "downloads": "Downloads", "videos": "Videos", "desktop": "Desktop",
	},

	Stages: map[engine.Stage]string{
		engine.Waiting:     "Waiting",
		engine.Looking:     "Connecting",
		engine.Downloading: "Downloading",
		engine.Converting:  "Converting",
		engine.Tagging:     "Adding cover and title",
		engine.Reading:     "Finding the lyrics",
		engine.Finished:    "Done",
		engine.Failed:      "Not downloaded",
	},
	Of:         func(done, total string) string { return done + " of " + total },
	Left:       func(time string) string { return time + " left" },
	DoneOf:     func(done, total int) string { return fmt.Sprintf("%d of %d done", done, total) },
	SureCancel: "Press esc again to cancel the download",

	Ready: "Done",
	Saved: func(n int, video bool) string {
		if video {
			return plural(n, "video saved to", "videos saved to")
		}
		return plural(n, "song saved to", "songs saved to")
	},
	NothingSaved: "Nothing was downloaded",
	NotSaved:     func(n int) string { return plural(n, "was not downloaded", "were not downloaded") },
	Reasons: map[engine.Reason]Message{
		engine.Unknown:     {"Something went wrong with this link.", "Try again. If it keeps failing, open an issue on GitHub with the message below."},
		engine.Offline:     {"The site cannot be reached.", "Check your internet connection and try again."},
		engine.Robot:       {"The site suspects you are a robot.", "Wait a few minutes, and turn off your VPN if you use one."},
		engine.Private:     {"This is private.", "Only its owner and the people they invited can see it."},
		engine.AgeLimit:    {"This video is age-restricted.", "Look for a version without the restriction, or sign in."},
		engine.Region:      {"This is blocked in your country.", "Look for another version of the song."},
		engine.Gone:        {"This does not exist anymore.", "Check that the link is complete, or look for another version."},
		engine.Unsupported: {"Apolo found no music at this link.", "Open the page of the song and copy the link from there."},
		engine.Live:        {"This is a live stream, or it has not started yet.", "Wait for it to end and try again."},
		engine.Refused:     {"The site refused the download.", "Wait a minute and try again."},
		engine.Disk:        {"The folder cannot be written to.", "Choose another folder or free up some disk space."},
		engine.Encrypted:   {"This site encrypts its songs.", "Find the same song on YouTube and paste that link."},
		engine.NoLogin:     {"The site did not recognize your account in Firefox.", "Open the site in Firefox, sign in and try again."},
		engine.Slow:        {"The site took too long to answer.", "Try again, or use a link with fewer songs."},
		engine.Later:       {"Left for later.", "The ones before it failed. Try again in a few minutes."},
		engine.Empty:       {"This playlist has no public songs.", "Check that it is set to public or unlisted."},
	},
	Halted: "Apolo stopped after several failures in a row.",
	Detail: "Detail",
	Copy:   "copy the message",

	NewVersion:   "Update available",
	FromTo:       func(from, to string) string { return "From " + from + " to " + to },
	Updated:      func(version string) string { return "updated to " + version },
	YouHave:      func(version string) string { return "You have " + version },
	NewsTitle:    "What's new",
	Updating:     "Updating",
	UpdatingWhy:  "Apolo reopens by itself.",
	UpdateFailed: Message{"The update did not work this time.", "Apolo keeps working in the version you have. Try again later."},

	Seeking:    "Looking for a new version",
	UpToDate:   "Apolo is up to date",
	ThisOne:    "What changed in this version",
	SeekFailed: Message{"Apolo could not look for a new version.", "Check your internet connection and try again in a few minutes."},
	NotYet:     Message{"A new version is on its way.", "Its files are still being prepared. Try again in a few minutes."},
	NotLocked:  Message{"There is a new version, but it is not safe to install yet.", "Its files could still be swapped. Tell us at github.com/ikerbrandao/Apolo/issues"},
	NotHere:    Message{"There is a new version, but Apolo may not change its own folder.", "Get it from github.com/ikerbrandao/Apolo/releases"},
	NotByMe:    Message{"Apolo does not update itself on this computer.", "With Scoop, use scoop update apolo. With Homebrew, use brew upgrade apolo."},

	SignIn: "Sign in with Firefox",
	LoginWhy: func(site string) string {
		return "Apolo can use your " + site + " account from Firefox, on that site only."
	},
	LoginHint: "Tip: open your account on this site in Firefox, and Apolo can use it to download.",

	Keys: Keys{
		Search: "search", Paste: "paste", Quit: "quit", Clear: "clear", Back: "back", Cancel: "cancel",
		Move: "move", Change: "change", Download: "download", Next: "next", Toggle: "select", All: "select or clear all",
		Confirm: "confirm", Open: "open", Up: "up one folder", NewFolder: "new folder", Create: "create",
		Save: "save here", OpenFolder: "open the folder", Another: "download another", Retry: "try again", Choose: "choose", Edit: "change",
		SignOut: "stop using Firefox", Update: "Update now", Later: "not now",
		Fix: "correct", Keep: "save", Home: "home", Commands: "commands",
	},

	Usage: `Apolo downloads songs and playlists from a link.

  apolo           open Apolo
  apolo <link>    open Apolo with a link

  --setup         download everything Apolo needs now
  --version       show the version
  --help          show this help
`,
	NoHome: "Apolo does not know where to keep its files, because the system does not name your personal folder.\n" +
		"Set HOME (on Windows, APPDATA and LOCALAPPDATA) and open Apolo again.\n",
}
