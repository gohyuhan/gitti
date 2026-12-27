package git

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"sync"

	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/utils"
)

// FilePathname is the label for display only ("old -> new" for a rename/copy); labels can collide.
// NewFilePathname is the exact current path and OldFilePathname the exact source path
// of a rename/copy (empty otherwise). NewFilePathname identifies the file: callers pass it to
// the file operations below, and git commands use these exact paths, never the label.
type FileStatus struct {
	FilePathname    string
	OldFilePathname string
	NewFilePathname string
	IndexState      string
	WorkTree        string
	HasConflict     bool
}

type GitFiles struct {
	statusMu        sync.RWMutex
	statusRefreshMu sync.Mutex
	repoPath        string
	filesStatus     []FileStatus
	filesPosition   map[string]int
	gitProcessLock  *GitProcessLock
	updateChannel   chan string
	logging         *logging.GittiLogging
}

// ------------------------------------
//
//	Initialize the git file status handler with shared dependencies
//
// ------------------------------------
func InitGitFile(updateChannel chan string, gitProcessLock *GitProcessLock, logging *logging.GittiLogging) *GitFiles {
	return InitGitFileAt("", updateChannel, gitProcessLock, logging)
}

// InitGitFileAt binds file-status reads to one worktree.
func InitGitFileAt(repoPath string, updateChannel chan string, gitProcessLock *GitProcessLock, logging *logging.GittiLogging) *GitFiles {
	gitFiles := GitFiles{
		repoPath:       repoPath,
		filesStatus:    make([]FileStatus, 0),
		gitProcessLock: gitProcessLock,
		updateChannel:  updateChannel,
		logging:        logging,
	}
	return &gitFiles
}

// ------------------------------------
//
//	Return a copy of all tracked/modified file statuses
//
// ------------------------------------
func (gf *GitFiles) FilesStatus() []FileStatus {
	gf.statusMu.RLock()
	defer gf.statusMu.RUnlock()
	copied := make([]FileStatus, len(gf.filesStatus))
	copy(copied, gf.filesStatus)
	return copied
}

func (gf *GitFiles) fileStatusByPath(path string) (FileStatus, bool) {
	gf.statusMu.RLock()
	defer gf.statusMu.RUnlock()
	index, ok := gf.filesPosition[path]
	if !ok {
		return FileStatus{}, false
	}
	return gf.filesStatus[index], true
}

// ------------------------------------
//
//	Return the path that a renamed file had before, or "" if the file is not renamed
//
// ------------------------------------
func (gf *GitFiles) RenamedFrom(filePathName string) string {
	file, _ := gf.fileStatusByPath(filePathName)
	if file.IndexState == "R" || file.WorkTree == "R" {
		return file.OldFilePathname
	}
	return ""
}

// ------------------------------------
//
//	Retrieve File Status
//
// ------------------------------------
func (gf *GitFiles) GetGitFilesStatus() {
	_ = gf.RefreshFilesStatus()
}

// RefreshFilesStatus returns an error when Git cannot refresh the file list.
func (gf *GitFiles) RefreshFilesStatus() error {
	gf.statusRefreshMu.Lock()
	defer gf.statusRefreshMu.Unlock()
	// -z keeps paths unquoted (spaces, non-ASCII) and NUL-terminates each entry
	gitArgs := []string{"status", "--porcelain", "-z", "--untracked-files=all"}

	var cmd *exec.Cmd
	if gf.repoPath == "" {
		cmd = executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	} else {
		cmd = executor.RunGitCmdAt(gf.repoPath, gitArgs, false)
	}
	gitOutput, err := cmd.Output()
	if err != nil {
		gf.logging.RegisterNewLog(logging.FILES_STATUS_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.FILES_STATUS_OPS, err.Error()), true)
		return err
	}

	files := strings.Split(strings.TrimSuffix(string(gitOutput), "\x00"), "\x00")

	modifiedFilesStatus := []FileStatus{}
	modifiedFilesPositionHashmap := make(map[string]int)

	for fieldIndex := 0; fieldIndex < len(files); fieldIndex++ {
		file := files[fieldIndex]
		if len(file) < 3 {
			continue
		}

		indexState := string(file[0])
		worktree := string(file[1])
		newFilePathName := file[3:]
		oldFilePathName := ""
		filePathName := QuoteFilePathName(newFilePathName)
		isRenameOrCopy := indexState == "R" || indexState == "C" || worktree == "R" || worktree == "C"
		if isRenameOrCopy && fieldIndex+1 < len(files) {
			// with -z the original path is the next entry
			fieldIndex++
			oldFilePathName = files[fieldIndex]
			filePathName = QuoteFilePathName(oldFilePathName) + " -> " + filePathName
		}
		hasConflict := isFilesInConflictState(indexState, worktree)

		modifiedFilesPositionHashmap[newFilePathName] = len(modifiedFilesStatus)
		modifiedFilesStatus = append(modifiedFilesStatus, FileStatus{
			FilePathname:    filePathName,
			OldFilePathname: oldFilePathName,
			NewFilePathname: newFilePathName,
			IndexState:      indexState,
			WorkTree:        worktree,
			HasConflict:     hasConflict,
		})
	}

	gf.statusMu.Lock()
	gf.filesPosition = modifiedFilesPositionHashmap
	gf.filesStatus = modifiedFilesStatus
	gf.statusMu.Unlock()
	return nil
}

// ------------------------------------
//
//	Return the path unchanged when it is plain, otherwise C-quoted the way git does
//	("a\nb", "say \"hi\"", "\033[31m") when it holds a control character (C0, DEL, C1), an
//	invalid UTF-8 byte, a double quote or a backslash. Non-ASCII stays raw, as with git's
//	core.quotePath=false. The result is one line, safe to show in the terminal, unambiguous
//	(a quoted form never equals a plain path), and git reads it back in patch headers.
//
// ------------------------------------
func QuoteFilePathName(filePathName string) string {
	isPlain := !strings.ContainsAny(filePathName, `"\`) && utils.EscapeControlCharacters(filePathName) == filePathName
	if isPlain {
		return filePathName
	}
	escapedFilePathName := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(filePathName)
	return `"` + utils.EscapeControlCharacters(escapedFilePathName) + `"`
}

// ------------------------------------
//
//	Return the pathspec that matches exactly this path: no glob (* ? [), no pathspec magic
//	(:!, :(top)), so a file named "[id].tsx" never also matches "i.tsx" or "d.tsx"
//
// ------------------------------------
func literalPathspec(filePathName string) string {
	return ":(literal)" + filePathName
}

// ------------------------------------
//
//	Return prefix+path the way git writes it on a ---/+++ patch line: C-quoted when needed, and
//	followed by a tab when it holds a space, so git apply keeps the whole name (trailing spaces too)
//
// ------------------------------------
func patchHeaderFilePathName(prefix string, filePathName string) string {
	headerFilePathName := QuoteFilePathName(prefix + filePathName)
	if strings.Contains(filePathName, " ") {
		headerFilePathName += "\t"
	}
	return headerFilePathName
}

// ------------------------------------
//
//	get the file diff content
//
// ------------------------------------
func (gf *GitFiles) GetFilesDiffInfo(ctx context.Context, fileStatus FileStatus, DiffType string) []string {
	filePathName := fileStatus.NewFilePathname
	var gitArgs []string
	switch DiffType {
	case GETSTAGEDDIFF:
		gitArgs = []string{"--cached", "--", literalPathspec(filePathName)}
	case GETUNSTAGEDDIFF:
		gitArgs = []string{"--", literalPathspec(filePathName)}
	case GETCOMBINEDDIFF:
		gitArgs = []string{"HEAD", "--", literalPathspec(filePathName)}
	}
	// the file is untracked
	isNewFile := fileStatus.WorkTree == "?" ||
		fileStatus.IndexState == "?" ||
		(fileStatus.IndexState == "U" && fileStatus.WorkTree == "A")

	if isNewFile {
		// empty file for git diff --no-index to compares two arbitrary files outside the Git index.
		nullFile := "/dev/null"
		if runtime.GOOS == "windows" {
			nullFile = "NUL"
		}
		gitArgs = []string{"--no-index", nullFile, "--", filePathName}
	}
	// single lines are staged from this output, so it must stay a plain patch whatever the user's
	// diff settings are (external diff tool, no or other path prefixes, less context)
	gitArgs = append([]string{"-c", "diff.suppressBlankEmpty=false", "diff", "--no-ext-diff", "--src-prefix=a/", "--dst-prefix=b/", "--unified=3"}, gitArgs...)

	cmdExecutor := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, true)
	gitOutput, err := cmdExecutor.Output()
	if err != nil {
		if ctx.Err() != nil {
			// This catches context.Canceled
			gf.logging.RegisterNewLog(logging.FILE_DIFF_OPS, "", logging.WARN, fmt.Sprintf("[%s CANCELLED]", logging.FILE_DIFF_OPS), true)
			return nil
		}
		exitError, ok := err.(*exec.ExitError)
		if ok {
			if exitError.ExitCode() != 1 {
				gf.logging.RegisterNewLog(logging.FILE_DIFF_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.FILE_DIFF_OPS, err.Error()), true)
				return nil
			}
		} else {
			gf.logging.RegisterNewLog(logging.FILE_DIFF_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.FILE_DIFF_OPS, err.Error()), true)
			return nil
		}
	}

	// remove only the newline that ends the output: the carriage return of a CRLF file and a last
	// line that holds only spaces are part of the file
	diff := strings.TrimSuffix(string(gitOutput), "\n")
	if diff == "" {
		return []string{}
	}
	return strings.Split(diff, "\n")
}

// ------------------------------------
//
//	Toggle a file's stage/unstage state based on its current status
//
// ------------------------------------
func (gf *GitFiles) StageOrUnstageFile(filePathName string) {
	if !gf.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer gf.gitProcessLock.ReleaseGitOpsLock()

	file, fileIndexExist := gf.fileStatusByPath(filePathName)
	if fileIndexExist {

		var gitArgs []string
		if file.IndexState == "?" && file.WorkTree == "?" {
			// not tracked
			gitArgs = []string{"add", "--", literalPathspec(filePathName)}
		} else if file.IndexState != " " && file.WorkTree != " " {
			// staged but have modification later
			gitArgs = []string{"add", "--", literalPathspec(filePathName)}
		} else if file.IndexState != " " && file.WorkTree == " " {
			// staged and no latest modification, so we need to unstage it or revert back
			gitArgs = []string{"reset", "--", literalPathspec(filePathName)}
			if file.IndexState == "R" && file.OldFilePathname != "" {
				// a staged rename is a deletion of the old path plus an addition, unstage both halves
				gitArgs = append(gitArgs, literalPathspec(file.OldFilePathname))
			}
			if file.IndexState == "A" {
				gitArgs = []string{"rm", "--cached", "--force", "--", literalPathspec(filePathName)}
			}
		} else if file.IndexState == " " && file.WorkTree != " " {
			// tracked but not staged
			gitArgs = []string{"add", "--", literalPathspec(filePathName)}
		}

		stageOrUnstageFileCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
		err := stageOrUnstageFileCmdExecutor.Run()
		gf.logging.RegisterNewLog(logging.STAGE_OR_UNSTAGE_FILE_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
		if err != nil {
			gf.logging.RegisterNewLog(logging.STAGE_OR_UNSTAGE_FILE_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.STAGE_OR_UNSTAGE_FILE_OPS, err.Error()), true)
		}
	}
}

// ------------------------------------
//
//	Stage all modified and untracked files
//
// ------------------------------------
func (gf *GitFiles) StageAllChanges() {
	if !gf.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer gf.gitProcessLock.ReleaseGitOpsLock()

	gitArgs := []string{"add", "."}
	stageAllCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	err := stageAllCmdExecutor.Run()
	gf.logging.RegisterNewLog(logging.STAGE_ALL_CHANGES_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
	if err != nil {
		gf.logging.RegisterNewLog(logging.STAGE_ALL_CHANGES_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.STAGE_ALL_CHANGES_OPS, err.Error()), true)
	}
}

// ------------------------------------
//
//	Unstage all currently staged files
//
// ------------------------------------
func (gf *GitFiles) UnstageAllChanges() {
	if !gf.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer gf.gitProcessLock.ReleaseGitOpsLock()

	gitArgs := []string{"reset"}
	unstageAllCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	err := unstageAllCmdExecutor.Run()
	gf.logging.RegisterNewLog(logging.UNSTAGE_ALL_CHANGES_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
	if err != nil {
		gf.logging.RegisterNewLog(logging.UNSTAGE_ALL_CHANGES_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.UNSTAGE_ALL_CHANGES_OPS, err.Error()), true)
	}
}

// ------------------------------------
//
//	Discard File changes
//
// ------------------------------------
func (gf *GitFiles) DiscardFileChanges(filePathName string, discardType string) {
	if !gf.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer gf.gitProcessLock.ReleaseGitOpsLock()

	needFilesStatusRefetch := false
	needToRunExecutor := true
	var gitArgs []string

	file, fileIndexExist := gf.fileStatusByPath(filePathName)
	if fileIndexExist {
		if file.HasConflict {
			return
		}

		switch discardType {
		case DISCARDWHOLE:
			gitArgs = []string{"checkout", "HEAD", "--", literalPathspec(filePathName)}
		case DISCARDUNSTAGE:
			gitArgs = []string{"checkout", "--", literalPathspec(filePathName)}
		case DISCARDUNTRACKED:
			gitArgs = []string{"clean", "-f", "--", literalPathspec(filePathName)}
			// although they are in worktree, they are actually tracked, therefore we need to use git rm -f <filename>
			if file.WorkTree == "A" || file.WorkTree == "C" || file.WorkTree == "R" {
				gitArgs = []string{"rm", "-f", "--", literalPathspec(filePathName)}
			}
			// we are refetching it actively here is because the clean doesn't trigger any write in .git folder
			// and therefore will not trigger the watcher event driven fetch for file status, so we trigger a fetch here
			// to prevent a "lag" in the UI
			needFilesStatusRefetch = true
		case DISCARDNEWLYADDEDORCOPIED:
			gitArgs = []string{"rm", "-f", "--", literalPathspec(filePathName)}
		case DISCARDANDREVERTRENAME:
			needToRunExecutor = false
			oldFilePathName := file.OldFilePathname
			newFilePathName := file.NewFilePathname

			// retrieve back the original file
			gitArgs = []string{"reset", "--", literalPathspec(oldFilePathName)}
			oldFileResetCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
			err := oldFileResetCmdExecutor.Run()
			gf.logging.RegisterNewLog(logging.RETRIEVE_ORIGINAL_FILE_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
			if err != nil {
				gf.logging.RegisterNewLog(logging.RETRIEVE_ORIGINAL_FILE_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.RETRIEVE_ORIGINAL_FILE_OPS, err.Error()), true)
				return
			}

			// revert the original file
			gitArgs = []string{"checkout", "--", literalPathspec(oldFilePathName)}
			oldFileRevertCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
			err = oldFileRevertCmdExecutor.Run()
			gf.logging.RegisterNewLog(logging.REVERT_ORIGINAL_FILE_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
			if err != nil {
				gf.logging.RegisterNewLog(logging.REVERT_ORIGINAL_FILE_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.REVERT_ORIGINAL_FILE_OPS, err.Error()), true)
				return
			}

			// revert and remove the "newly named" file
			gitArgs = []string{"reset", "--", literalPathspec(newFilePathName)}
			newFileResetCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
			err = newFileResetCmdExecutor.Run()
			gf.logging.RegisterNewLog(logging.REVERT_NEWLY_NAMED_FILE_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
			if err != nil {
				gf.logging.RegisterNewLog(logging.REVERT_NEWLY_NAMED_FILE_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.REVERT_NEWLY_NAMED_FILE_OPS, err.Error()), true)
				return
			}

			// remove the "newly named" file
			gitArgs = []string{"clean", "-f", "--", literalPathspec(newFilePathName)}
			newFileDiscardCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
			err = newFileDiscardCmdExecutor.Run()
			gf.logging.RegisterNewLog(logging.REMOVE_NEWLY_NAMED_FILE_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
			if err != nil {
				gf.logging.RegisterNewLog(logging.REMOVE_NEWLY_NAMED_FILE_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.REMOVE_NEWLY_NAMED_FILE_OPS, err.Error()), true)
				return
			}
			needFilesStatusRefetch = true
		}

		if needToRunExecutor {
			changesDiscardCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
			err := changesDiscardCmdExecutor.Run()
			gf.logging.RegisterNewLog(logging.DISCARD_FILE_CHANGES_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
			if err != nil {
				gf.logging.RegisterNewLog(logging.DISCARD_FILE_CHANGES_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.DISCARD_FILE_CHANGES_OPS, err.Error()), true)
			}
		}

		if needFilesStatusRefetch {
			go func() {
				gf.GetGitFilesStatus()
				gf.updateChannel <- GIT_FILES_STATUS_UPDATE
			}()
		}
	}
}

// ------------------------------------
//
//	Resolve a conflicted file using the specified resolution strategy
//
// ------------------------------------
func (gf *GitFiles) GitResolveConflict(filePathName string, resolveType string) {
	if !gf.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer gf.gitProcessLock.ReleaseGitOpsLock()

	var gitArgs []string

	file, fileIndexExist := gf.fileStatusByPath(filePathName)
	if fileIndexExist {
		if !file.HasConflict {
			return
		}
		switch resolveType {
		case RESETCONFLICT:
			gitArgs = []string{"checkout", "-m", "--", literalPathspec(filePathName)}
		case CONFLICTACCEPTOURSCHANGES:
			gitArgs = []string{"checkout", "--ours", "--", literalPathspec(filePathName)}
			if !gf.hasConflictStage(filePathName, "2") {
				gitArgs = []string{"rm", "--quiet", "--", literalPathspec(filePathName)}
			}
		case CONFLICTACCEPTTHEIRSCHANGES:
			gitArgs = []string{"checkout", "--theirs", "--", literalPathspec(filePathName)}
			if !gf.hasConflictStage(filePathName, "3") {
				gitArgs = []string{"rm", "--quiet", "--", literalPathspec(filePathName)}
			}
		default:
			return
		}
		commands := [][]string{gitArgs}
		if gitArgs[0] == "checkout" && resolveType != RESETCONFLICT {
			// staging the chosen version marks the conflict as resolved
			commands = append(commands, []string{"add", "--force", "--", literalPathspec(filePathName)})
		}
		for _, gitArgs := range commands {
			err := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false).Run()
			gf.logging.RegisterNewLog(logging.RESOLVE_CONFLICT_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
			if err != nil {
				gf.logging.RegisterNewLog(logging.RESOLVE_CONFLICT_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.RESOLVE_CONFLICT_OPS, err.Error()), true)
				return
			}
		}
	}
}

// ------------------------------------
//
//	Report whether the index holds the given version of a conflicted file: stage 2 is ours, stage 3
//	is theirs. A side without a version has deleted, moved or never had the file, so accepting
//	that side removes the file.
//
// ------------------------------------
func (gf *GitFiles) hasConflictStage(filePathName string, stage string) bool {
	output, err := executor.GittiCmdExecutor.RunGitCmd([]string{"ls-files", "--unmerged", "-z", "--", literalPathspec(filePathName)}, false).Output()
	if err != nil {
		return true
	}
	// each entry is "<mode> <hash> <stage>\t<path>"
	for entry := range strings.SplitSeq(string(output), "\x00") {
		info, _, _ := strings.Cut(entry, "\t")
		if strings.HasSuffix(info, " "+stage) {
			return true
		}
	}
	return false
}
