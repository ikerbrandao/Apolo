package tools

import "os"

// On Windows a folder cannot be renamed while a file in it is open, so an open
// lock file is all it takes.

func share(*os.File) error { return nil }

func alone(string) (free func(), ok bool) { return func() {}, true }
