package tools

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Up to version 1.6 David was called Apolo. A copy from back then keeps its name
// when it updates itself, because that is what its owner types, and gets the new
// name on top. Both are the same file.
const (
	command    = "david"
	oldCommand = "apolo"
)

// Name is what the program calls itself next to its version. The versions named
// Apolo only let another Apolo take their place, so a file with that name is one.
func Name() string {
	if p, err := os.Executable(); err == nil && called(p, oldCommand) {
		return "Apolo"
	}
	return "David"
}

func called(path, name string) bool { return strings.EqualFold(filepath.Base(path), exe(name)) }

// Answer makes sure that the shell finds the program as david, and also as DAVID
// or David: Windows and macOS do not care about capitals, but Linux does. It
// leaves alone what is there already, and folders the shell does not look into.
func Answer() {
	if me, err := self(); err == nil && onPath(filepath.Dir(me)) {
		answer(me)
	}
}

func answer(me string) {
	main := filepath.Join(filepath.Dir(me), exe(command))
	if called(me, oldCommand) {
		_ = os.Link(me, main)
	}
	if runtime.GOOS == "windows" || !same(me, main) {
		return
	}
	for _, name := range spellings(command) {
		_ = os.Symlink(command, filepath.Join(filepath.Dir(me), name))
	}
}

// twins returns the other names of a program file, which have to change with it.
func twins(me string) (out []string) {
	for _, name := range []string{command, oldCommand} {
		other := filepath.Join(filepath.Dir(me), exe(name))
		if !called(me, name) && same(me, other) {
			out = append(out, other)
		}
	}
	return out
}

// same tells whether two names belong to one file. Symbolic links do not count.
func same(a, b string) bool {
	x, err := os.Lstat(a)
	if err != nil {
		return false
	}
	y, err := os.Lstat(b)
	return err == nil && os.SameFile(x, y)
}

// spellings are all ways to write a word with capitals.
func spellings(word string) (out []string) {
	for bits := 1; bits < 1<<len(word); bits++ {
		var b strings.Builder
		for i, r := range word {
			if bits>>i&1 == 1 {
				b.WriteString(strings.ToUpper(string(r)))
			} else {
				b.WriteRune(r)
			}
		}
		out = append(out, b.String())
	}
	return out
}

// onPath tells whether the shell looks for programs in a folder.
func onPath(dir string) bool {
	want, err := os.Stat(dir)
	if err != nil {
		return false
	}
	for _, p := range filepath.SplitList(os.Getenv("PATH")) {
		if st, err := os.Stat(p); err == nil && os.SameFile(st, want) {
			return true
		}
	}
	return false
}
