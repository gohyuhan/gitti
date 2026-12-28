package keymap

import "strings"

// FileError tells why the user's file is not used.
type FileError struct{ Problems []string }

func (err FileError) Error() string { return strings.Join(err.Problems, "\n") }
