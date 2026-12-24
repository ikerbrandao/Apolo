// Package i18n holds every word Apolo shows. To add a language, copy en.go,
// translate it and add it to Languages.
package i18n

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/ikerbrandao/Apolo/internal/engine"
)

// Text is one language.
type Text struct {
	Itself      string // the name of the language, in that language
	Tagline     string
	Placeholder string

	ClipHint string // what enter does while a copied link is offered

	Search, SearchHow string // a button, and the key for it

	Leave, LeaveBusy, LeaveYes, LeaveNo string // before Apolo closes

	Commands     [3]Command // in the order of the constants below
	CommandsHere string     // the title of the list
	NoCommand    Message

	// The screen with what is true for every download.
	Settings, Songs, Videos, Language string

	Looking, LookingList string
	Preparing            string
	PreparingWhy         string
	InstallLater         Message
	PreparingFailed      Message
	NoFFmpeg             func(command string) Message
	NoLink, ManyLinks    Message
	Protected            func(service string) Message

	AskTitle, AskSong, AskList string

	Kind, Format, Quality, Folder, Tracks string
	Music, Video, Best                    string
	About                                 map[string]string // by audio format
	AboutVideo                            string
	Picked                                func(n, total int) string
	Hidden                                func(n int) string
	Download                              func(n int, video bool) string
	Count                                 func(n int) string
	Untitled                              string

	Owned             func(n, total int) string // songs that are in the folder already
	Again, OpenFolder string                    // instead of Download

	Lyrics, No, Yes, AboutLyrics string
	WithLyrics                   func(n, total int) string // how many songs got them

	// The screen that corrects the name of a song.
	Name, FixTags, File, OnSite string
	TagNames                    [3]string // title, artist, album
	NoArtist, Optional          string    // shown in empty fields
	FromSite                    string    // the same, for the album of a song in a playlist

	SaveHere, Computer, NewFolder, NewFolderName string
	FolderError                                  string
	Places                                       map[string]string

	Stages     map[engine.Stage]string
	Of         func(done, total string) string
	Left       func(time string) string
	DoneOf     func(done, total int) string
	SureCancel string

	Ready        string
	Saved        func(n int, video bool) string
	NothingSaved string
	NotSaved     func(n int) string
	Reasons      map[engine.Reason]Message
	Halted       string // comes before what to do about the last failure
	Detail, Copy string

	NewVersion   string
	FromTo       func(from, to string) string
	Updated      func(version string) string // a moment after the update
	YouHave      func(version string) string
	NewsTitle    string // the heading of the notes that are in this language
	Updating     string
	UpdatingWhy  string
	UpdateFailed Message

	// What /update says when there is nothing to install.
	Seeking    string
	UpToDate   string
	ThisOne    string // the title of the notes of the running version
	SeekFailed Message
	NotYet     Message // the files are still on their way
	NotLocked  Message // its files could still be replaced by others
	NotHere    Message // the program file belongs to someone else
	NotByMe    Message // Scoop or Homebrew do it

	SignIn    string                   // a button
	LoginWhy  func(site string) string // what it does
	LoginHint string                   // for people without Firefox

	Keys Keys

	Usage  string
	NoHome string // the system does not tell where files of the user go
}

// Command is something to type after a slash.
type Command struct{ Name, What string }

// The commands.
const (
	Settings = iota
	Help
	Update
)

// Message says what happened and what to do about it.
type Message struct{ What, Fix string }

// Keys are the labels of the keyboard hints.
type Keys struct {
	Search, Paste, Quit, Clear, Back, Cancel, Move, Change, Download, Next string
	Toggle, All, Confirm, Open, Save, Up, NewFolder, Create                string
	OpenFolder, Another, Retry, Choose, Edit, SignOut, Update, Later       string
	Fix, Keep, Home, Commands                                              string
}

// Languages are the ones Apolo speaks, by two letter code.
var Languages = map[string]*Text{
	"en": &english,
	"pt": &portuguese,
}

// Codes lists the languages in a fixed order.
func Codes() []string { return slices.Sorted(maps.Keys(Languages)) }

// For returns the table for the first code Apolo knows, such as "pt-BR".
// English is the fallback.
func For(langs ...string) *Text {
	for _, lang := range langs {
		if len(lang) >= 2 {
			if t := Languages[strings.ToLower(lang[:2])]; t != nil {
				return t
			}
		}
	}
	return &english
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
