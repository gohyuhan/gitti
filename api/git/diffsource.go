package git

import (
	"os"
	"path/filepath"
	"time"
)

// DiffSource is what the diffs of a changed file are made from: the versions of the file in the
// last commit and in the index, and the file itself. The zero value is never current.
type DiffSource struct {
	status    FileStatus
	file      os.FileInfo // nil when the file does not exist
	isSettled bool        // the file cannot change again without a new modification time
}

// ------------------------------------
//
//	Read the source of the diffs of a changed file. Read it before the diffs, so that a change in
//	between makes the next source differ.
//
// ------------------------------------
func (gf *GitFiles) DiffSource(fileStatus FileStatus) DiffSource {
	if gf.repoPath == "" {
		return DiffSource{}
	}
	file, err := os.Lstat(filepath.Join(gf.repoPath, fileStatus.NewFilePathname))
	if os.IsNotExist(err) {
		return DiffSource{status: fileStatus, isSettled: true}
	}
	if err != nil || file.IsDir() {
		// a submodule changes without a change of its folder
		return DiffSource{}
	}
	// Windows reads the identity of a file at the first comparison, so compare now
	if !os.SameFile(file, file) {
		return DiffSource{}
	}
	return DiffSource{status: fileStatus, file: file, isSettled: isModificationTimeSettled(file.ModTime())}
}

// ------------------------------------
//
//	Report whether a change from now on gets a later modification time than modified
//
// ------------------------------------
func isModificationTimeSettled(modified time.Time) bool {
	// some file systems store whole seconds, in steps of up to two. The others follow the clock of
	// the system, which moves in steps of up to 16 milliseconds.
	step := 2 * time.Second
	if modified.Nanosecond()%int(time.Millisecond) != 0 {
		step = 100 * time.Millisecond
	}
	return time.Since(modified) > step
}

// ------------------------------------
//
//	Report whether the diffs made from s are still right for the later source
//
// ------------------------------------
func (source DiffSource) IsCurrent(later DiffSource) bool {
	if !source.isSettled || source.status != later.status || (source.file == nil) != (later.file == nil) {
		return false
	}
	return source.file == nil || os.SameFile(source.file, later.file) && source.file.Size() == later.file.Size() &&
		source.file.Mode() == later.file.Mode() && source.file.ModTime().Equal(later.file.ModTime())
}
