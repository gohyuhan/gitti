package git

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"unicode/utf8"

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
		gitArgs = []string{"diff", "--cached", "--", literalPathspec(filePathName)}
	case GETUNSTAGEDDIFF:
		gitArgs = []string{"diff", "--", literalPathspec(filePathName)}
	case GETCOMBINEDDIFF:
		gitArgs = []string{"diff", "HEAD", "--", literalPathspec(filePathName)}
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
		gitArgs = []string{"diff", "--no-index", nullFile, "--", filePathName}
	}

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

	fileDiffLines := processGeneralGitOpsOutputIntoStringArray(gitOutput)
	return fileDiffLines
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
//	Stage a single diff line from the given file by generating and applying a minimal patch
//
// ------------------------------------
func (gf *GitFiles) StageLine(filePathName string, diffContentStringArray []string, startFromIndex int, stageLineIndex int) {
	// Acquire Git process lock to ensure no other Git operations are running concurrently.
	if !gf.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer gf.gitProcessLock.ReleaseGitOpsLock()

	// Calculate the index of the line relative to the start of the diff chunk
	actualStageLineIndex := stageLineIndex - startFromIndex

	// Bounds check to prevent panic and ensure we only process modified lines (+/-)
	if actualStageLineIndex < 0 || actualStageLineIndex >= len(diffContentStringArray) {
		gf.logging.RegisterNewLog(logging.STAGE_LINE_OPS, "", logging.WARN, "Invalid line index which will cause panic", false)
		return
	}
	selectedLine := diffContentStringArray[actualStageLineIndex]
	isHunkLine := actualStageLineIndex > diffHunkStartIndex(diffContentStringArray)
	isAddition := isHunkLine && strings.HasPrefix(selectedLine, "+")
	isDeletion := isHunkLine && strings.HasPrefix(selectedLine, "-")
	if !isAddition && !isDeletion {
		gf.logging.RegisterNewLog(logging.STAGE_LINE_OPS, "", logging.WARN, "Selected line is not a changes", false)
		return
	}

	_, fileIndexExist := gf.fileStatusByPath(filePathName)
	if fileIndexExist {
		// Create a temporary patch file.
		// This file will hold the unified diff content for the specific line we want to stage.
		tempPatchFile, err := os.CreateTemp("", "gitti-patch-stage-*")
		if err != nil {
			gf.logging.RegisterNewLog(logging.STAGE_LINE_OPS, "", logging.ERROR, fmt.Sprintf("[CREATE TEMP FILE ERROR]: %s", err.Error()), false)
			return
		}
		// Ensure the file is cleaned up (deleted) after function exits
		defer os.Remove(tempPatchFile.Name())

		var gitArgs []string
		// Generate and write the patch content.
		// We generate a custom patch that isolates the specific line change and write it to the temp file.
		_, writeErr := tempPatchFile.WriteString(generateStageLinePatchString(diffContentStringArray, actualStageLineIndex, filePathName))
		if writeErr != nil {
			tempPatchFile.Close() // Close before return
			gf.logging.RegisterNewLog(logging.STAGE_LINE_OPS, "", logging.ERROR, fmt.Sprintf("[WRITE PATCH ERROR]: %s", writeErr.Error()), false)
			return
		}
		// Close the file descriptor so Git can read it safely
		closeErr := tempPatchFile.Close()
		if closeErr != nil {
			gf.logging.RegisterNewLog(logging.STAGE_LINE_OPS, "", logging.ERROR, fmt.Sprintf("[CLOSE TEMP FILE ERROR]: %s", closeErr.Error()), false)
			return
		}

		// Apply the patch to the index.
		// We use `git apply --cached` to apply the patch to the staging area only.
		// --recount: Allow overlapping hunks if offsets change.
		// --whitespace=nowarn: Ignore whitespace warnings.
		gitArgs = []string{"apply", "--cached", "--recount", "--whitespace=nowarn", tempPatchFile.Name()}
		stageLineCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
		err = stageLineCmdExecutor.Run()
		gf.logging.RegisterNewLog(logging.STAGE_LINE_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
		if err != nil {
			gf.logging.RegisterNewLog(logging.STAGE_LINE_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.STAGE_LINE_OPS, err.Error()), true)
		}

		// Update file status to reflect changes
		gf.GetGitFilesStatus()
		gf.updateChannel <- GIT_EDIT_LINE_DETAILS_AND_FILES_UPDATE
	}
}

// ------------------------------------
//
//	generateStageLinePatchString creates a patch string for a single line from a larger diff.
//	It keeps the target line as a change, converts other changes in the same context to "context lines",
//	and preserves existing context lines. This effectively isolates the chosen line for staging/unstaging.
//
// ------------------------------------
func generateStageLinePatchString(diffContentStringArray []string, actualStageLineIndex int, filePathName string) string {
	var stageLinePatchString strings.Builder
	// We need to track if the previous line was skipped to handle "\ No newline" markers correctly.
	lastLineWasSkipped := false

	// header lines (diff, index, ---, +++) only appear before the first hunk; inside a hunk
	// a "--- x" line is the deletion of "-- x", so classify lines by position, not by prefix
	hunkStartIndex := diffHunkStartIndex(diffContentStringArray)
	for index, diffLine := range diffContentStringArray {
		isHunkLine := index > hunkStartIndex
		if utf8.RuneCountInString(diffLine) > 0 {
			// ---------------------------------------------------------
			// HANDLE SPECIAL MARKERS (\ No newline)
			// ---------------------------------------------------------
			// If the previous line was skipped (e.g. an unstaged addition),
			// we likely need to skip this marker too, otherwise it might attach
			// to a context line that shouldn't have it.
			if strings.HasPrefix(diffLine, "\\ No newline") {
				if lastLineWasSkipped {
					continue
				}
				stageLinePatchString.WriteString(diffLine)
				stageLinePatchString.WriteString("\n")
				continue
			}
			if !isHunkLine && strings.HasPrefix(diffLine, "deleted file mode") {
				continue
			}
			if !isHunkLine && strings.HasPrefix(diffLine, "+++ /dev/null") {
				stageLinePatchString.WriteString("+++ ")
				stageLinePatchString.WriteString(patchHeaderFilePathName("b/", filePathName))
				stageLinePatchString.WriteString("\n")
				lastLineWasSkipped = false
				continue
			}
			// If this is the line we want to stage, include it exactly as is (e.g., "+ line" or "- line").
			if index == actualStageLineIndex {
				stageLinePatchString.WriteString(diffLine)
				stageLinePatchString.WriteString("\n")
				lastLineWasSkipped = false
				continue
			}
			// For other lines in the diff hunk:
			if isHunkLine && strings.HasPrefix(diffLine, "-") {
				// If it's a deletion line ("- content"), convert it to a context line ("  content").
				// This means "treat this as existing unchanged content" in the patch context.
				if utf8.RuneCountInString(diffLine) > 1 {
					stageLinePatchString.WriteString(" ")
					stageLinePatchString.WriteString(diffLine[1:])
					stageLinePatchString.WriteString("\n")
				} else {
					stageLinePatchString.WriteString(" \n")
				}
				lastLineWasSkipped = false
			} else if isHunkLine && strings.HasPrefix(diffLine, "+") {
				// If it's an addition line ("+ content"), skip it.
				// We don't want to include other additions in this specific single-line patch.
				lastLineWasSkipped = true
				continue
			} else {
				// For context lines (starting with space) or header lines, keep them as is.
				stageLinePatchString.WriteString(diffLine)
				stageLinePatchString.WriteString("\n")
				lastLineWasSkipped = false
			}
		} else {
			stageLinePatchString.WriteString("\n")
			lastLineWasSkipped = false
		}
	}
	return stageLinePatchString.String()
}

// ------------------------------------
//
//	Unstage a single diff line from the given file by generating and applying a reverse patch
//
// ------------------------------------
func (gf *GitFiles) UnstageLine(filePathName string, diffContentStringArray []string, startFromIndex int, unStageLineIndex int) {
	// Acquire Git process lock.
	if !gf.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer gf.gitProcessLock.ReleaseGitOpsLock()

	// Calculate the index of the line relative to the start of the diff chunk
	actualUnStageLineIndex := unStageLineIndex - startFromIndex

	// Bounds check to prevent panic and ensure we only process modified lines (+/-)
	if actualUnStageLineIndex < 0 || actualUnStageLineIndex >= len(diffContentStringArray) {
		gf.logging.RegisterNewLog(logging.UNSTAGE_LINE_OPS, "", logging.WARN, "Invalid line index which will cause panic", false)
		return
	}
	selectedLine := diffContentStringArray[actualUnStageLineIndex]
	isHunkLine := actualUnStageLineIndex > diffHunkStartIndex(diffContentStringArray)
	isAddition := isHunkLine && strings.HasPrefix(selectedLine, "+")
	isDeletion := isHunkLine && strings.HasPrefix(selectedLine, "-")
	if !isAddition && !isDeletion {
		gf.logging.RegisterNewLog(logging.UNSTAGE_LINE_OPS, "", logging.WARN, "Selected line is not a changes", false)
		return
	}

	file, fileIndexExist := gf.fileStatusByPath(filePathName)
	if fileIndexExist {

		if file.IndexState == "?" && file.WorkTree == "?" {
			// not tracked
			gf.logging.RegisterNewLog(logging.UNSTAGE_LINE_OPS, "", logging.WARN, "Selected file is not tracked", false)
			return
		}

		// Create a temporary patch file.
		tempPatchFile, err := os.CreateTemp("", "gitti-patch-unstage-*")
		if err != nil {
			gf.logging.RegisterNewLog(logging.UNSTAGE_LINE_OPS, "", logging.ERROR, fmt.Sprintf("[CREATE TEMP FILE ERROR]: %s", err.Error()), false)
			return
		}
		// Ensure the file is cleaned up (deleted) after function exits
		defer os.Remove(tempPatchFile.Name())

		var gitArgs []string
		// Generate and write the patch content.
		// We reuse generateStageLinePatchString because the patch structure is the same.
		// The difference is in how we apply it (using --reverse).
		_, writeErr := tempPatchFile.WriteString(generateUnstageLinePatchString(diffContentStringArray, actualUnStageLineIndex, filePathName))
		if writeErr != nil {
			gf.logging.RegisterNewLog(logging.UNSTAGE_LINE_OPS, "", logging.ERROR, fmt.Sprintf("[WRITE TEMP FILE ERROR]: %s", writeErr.Error()), false)
			tempPatchFile.Close() // Close before return
			return
		}
		// Close the file descriptor so Git can read it safely
		closeErr := tempPatchFile.Close()
		if closeErr != nil {
			gf.logging.RegisterNewLog(logging.UNSTAGE_LINE_OPS, "", logging.ERROR, fmt.Sprintf("[CLOSE TEMP FILE ERROR]: %s", closeErr.Error()), false)
			return
		}

		// Apply the patch in reverse to the index.
		// `git apply --reverse` effectively undoes the change described in the patch.
		// Since the patch describes adding/removing the line, reversing it unstages that change.
		gitArgs = []string{"apply", "--cached", "--recount", "--reverse", "--whitespace=nowarn", tempPatchFile.Name()}
		unStageLineCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
		err = unStageLineCmdExecutor.Run()
		gf.logging.RegisterNewLog(logging.UNSTAGE_LINE_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
		if err != nil {
			gf.logging.RegisterNewLog(logging.UNSTAGE_LINE_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.UNSTAGE_LINE_OPS, err.Error()), true)
		}

		// Update file status to reflect changes
		gf.GetGitFilesStatus()
		gf.updateChannel <- GIT_EDIT_LINE_DETAILS_AND_FILES_UPDATE
	}
}

// ------------------------------------
//
//	Generate unstage line patch string
//
// ------------------------------------
func generateUnstageLinePatchString(diffContentStringArray []string, actualUnStageLineIndex int, filePathName string) string {
	var unStageLinePatchString strings.Builder
	lastLineWasSkipped := false

	// header lines (diff, index, ---, +++) only appear before the first hunk; inside a hunk
	// a "--- x" line is the deletion of "-- x", so classify lines by position, not by prefix
	hunkStartIndex := diffHunkStartIndex(diffContentStringArray)
	for index, diffLine := range diffContentStringArray {
		isHunkLine := index > hunkStartIndex
		if utf8.RuneCountInString(diffLine) > 0 {
			// ---------------------------------------------------------
			// HANDLE SPECIAL MARKERS (\ No newline)
			// ---------------------------------------------------------
			if strings.HasPrefix(diffLine, "\\ No newline") {
				if lastLineWasSkipped {
					continue
				}
				unStageLinePatchString.WriteString(diffLine)
				unStageLinePatchString.WriteString("\n")
				continue
			}
			// This is the specific line the user wants to UNSTAGE.
			// Keep it exactly as is (+ or -). The --reverse flag in the command will flip it.
			if index == actualUnStageLineIndex {
				unStageLinePatchString.WriteString(diffLine)
				unStageLinePatchString.WriteString("\n")
				lastLineWasSkipped = false
				continue
			}

			if !isHunkLine && strings.HasPrefix(diffLine, "new file mode") {
				continue
			}
			if !isHunkLine && strings.HasPrefix(diffLine, "--- /dev/null") {
				unStageLinePatchString.WriteString("--- ")
				unStageLinePatchString.WriteString(patchHeaderFilePathName("a/", filePathName))
				unStageLinePatchString.WriteString("\n")
				lastLineWasSkipped = false
				continue
			}

			// Handle unselected lines
			if isHunkLine && strings.HasPrefix(diffLine, "+") {
				// This is a staged addition. It IS currently in the Index.
				// We convert it to a context line (starts with space) so Git can anchor the patch.
				if utf8.RuneCountInString(diffLine) > 1 {
					unStageLinePatchString.WriteString(" ")
					unStageLinePatchString.WriteString(diffLine[1:])
					unStageLinePatchString.WriteString("\n")
				} else {
					unStageLinePatchString.WriteString(" \n")
				}
				lastLineWasSkipped = false
			} else if isHunkLine && strings.HasPrefix(diffLine, "-") {
				// This is a staged deletion. It IS NOT in the Index anymore.
				// We must discard it entirely or the patch will fail to find the anchor.
				lastLineWasSkipped = true
				continue

			} else {
				// Keep Headers (diff, index, ---, +++, @@) and existing Context lines.
				unStageLinePatchString.WriteString(diffLine)
				unStageLinePatchString.WriteString("\n")
				lastLineWasSkipped = false
			}
		} else {
			// Handle empty lines in the source code
			unStageLinePatchString.WriteString("\n")
			lastLineWasSkipped = false
		}
	}
	return unStageLinePatchString.String()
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
			// "D" in the index column means our side deleted the file (DU, DD): accepting ours is removing it
			if file.IndexState == "D" {
				gitArgs = []string{"rm", "--quiet", "--", literalPathspec(filePathName)}
			}
		case CONFLICTACCEPTTHEIRSCHANGES:
			gitArgs = []string{"checkout", "--theirs", "--", literalPathspec(filePathName)}
			// "D" in the worktree column means their side deleted the file (UD, DD): accepting theirs is removing it
			if file.WorkTree == "D" {
				gitArgs = []string{"rm", "--quiet", "--", literalPathspec(filePathName)}
			}
		default:
			return
		}
		changesDiscardCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
		err := changesDiscardCmdExecutor.Run()
		gf.logging.RegisterNewLog(logging.DISCARD_FILE_CHANGES_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
		if err != nil {
			gf.logging.RegisterNewLog(logging.RESOLVE_CONFLICT_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.RESOLVE_CONFLICT_OPS, err.Error()), true)
		}
	}
}

// ------------------------------------
//
//		       Discard Line Change
//	  * GitDiscardFileLineChange discards a specific line change from either the Index (unstage) or the Worktree (discard).
//	    It works by generating a "reverse patch" for that specific line and applying it via 'git apply'.
//
// ------------------------------------
func (gf *GitFiles) GitDiscardFileLineChange(filePathName string, diffContentStringArray []string, startFromIndex int, discardLineIndex int, stageStatus string) {
	// Acquire Git process lock to ensure no other Git operations are running concurrently.
	if !gf.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer gf.gitProcessLock.ReleaseGitOpsLock()

	// Calculate the index of the line relative to the start of the diff chunk
	actualDiscardLineIndex := discardLineIndex - startFromIndex

	// Bounds check to prevent panic and ensure we only process modified lines (+/-)
	if actualDiscardLineIndex < 0 || actualDiscardLineIndex >= len(diffContentStringArray) {
		gf.logging.RegisterNewLog(logging.DISCARD_LINE_CHANGES_OPS, "", logging.WARN, "Invalid line index which will cause panic", false)
		return
	}
	selectedLine := diffContentStringArray[actualDiscardLineIndex]
	isHunkLine := actualDiscardLineIndex > diffHunkStartIndex(diffContentStringArray)
	isAddition := isHunkLine && strings.HasPrefix(selectedLine, "+")
	isDeletion := isHunkLine && strings.HasPrefix(selectedLine, "-")
	if !isAddition && !isDeletion {
		gf.logging.RegisterNewLog(logging.DISCARD_LINE_CHANGES_OPS, "", logging.WARN, "Selected line is not a modified line", false)
		return
	}

	_, fileIndexExist := gf.fileStatusByPath(filePathName)
	if fileIndexExist {
		// Create a temporary patch file.
		// This file will hold the unified diff content for the specific line we want to reverse.
		tempPatchFile, createErr := os.CreateTemp("", "gitti-patch-discard-line-change-*")
		if createErr != nil {
			gf.logging.RegisterNewLog(logging.DISCARD_LINE_CHANGES_OPS, "", logging.ERROR, fmt.Sprintf("[CREATE TEMP FILE ERROR]: %s", createErr.Error()), false)
			return
		}
		// Ensure the file is cleaned up (deleted) after function exits
		defer os.Remove(tempPatchFile.Name())

		var gitArgs []string
		var writeErr error

		// Generate and write the patch content.
		// We reuse generateStageLinePatchString because the patch structure is the same.
		_, writeErr = tempPatchFile.WriteString(generateDiscardLinePatchString(diffContentStringArray, actualDiscardLineIndex, filePathName))
		if writeErr != nil {
			gf.logging.RegisterNewLog(logging.DISCARD_LINE_CHANGES_OPS, "", logging.ERROR, fmt.Sprintf("[WRITE TEMP FILE ERROR]: %s", writeErr.Error()), false)
			tempPatchFile.Close() // Close before return
			return
		}
		// Close the file descriptor so Git can read it safely
		closeErr := tempPatchFile.Close()
		if closeErr != nil {
			gf.logging.RegisterNewLog(logging.DISCARD_LINE_CHANGES_OPS, "", logging.ERROR, fmt.Sprintf("[CLOSE TEMP FILE ERROR]: %s", closeErr.Error()), false)
			return
		}

		switch stageStatus {
		case STAGE:
			gitArgs = []string{"apply", "--cached", "--unidiff-zero", "--recount", "--whitespace=nowarn", tempPatchFile.Name()}
		case UNSTAGE:
			gitArgs = []string{"apply", "--unidiff-zero", "--recount", "--whitespace=nowarn", tempPatchFile.Name()}
		}

		discardLineCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
		err := discardLineCmdExecutor.Run()
		gf.logging.RegisterNewLog(logging.DISCARD_LINE_CHANGES_OPS, strings.Join(gitArgs, " "), logging.INFO, "", false)
		if err != nil {
			gf.logging.RegisterNewLog(logging.DISCARD_LINE_CHANGES_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.DISCARD_LINE_CHANGES_OPS, err.Error()), false)
		}
		// Update file status to reflect changes
		gf.GetGitFilesStatus()
		gf.updateChannel <- GIT_EDIT_LINE_DETAILS_AND_FILES_UPDATE

	}
}

// ------------------------------------
//
//	generateDiscardLinePatchString constructs a unified diff patch that inverses the change of a single line.
//	To make the patch apply cleanly even if there are other changes in the same chunk:
//	1. The TARGET line's operator is swapped (+ becomes -, - becomes +) to "undo" it.
//	2. OTHER added lines (+) are converted to context space (' ') because they already exist in the target state.
//	3. OTHER deleted lines (-) are skipped because they do not exist in the target state.
//	4. Special /dev/null paths are transformed to actual file paths for newly added/deleted files.
//
// ------------------------------------
func generateDiscardLinePatchString(diffContentStringArray []string, actualDiscardLineIndex int, filePathName string) string {
	var discardLinePatchString strings.Builder

	lastLineWasSkipped := false
	// header lines (diff, index, ---, +++) only appear before the first hunk; inside a hunk
	// a "--- x" line is the deletion of "-- x", so classify lines by position, not by prefix
	hunkStartIndex := diffHunkStartIndex(diffContentStringArray)
	for index, diffLine := range diffContentStringArray {
		isHunkLine := index > hunkStartIndex
		if utf8.RuneCountInString(diffLine) > 0 {
			// ---------------------------------------------------------
			// HANDLE SPECIAL MARKERS AND HEADERS
			// ---------------------------------------------------------
			if strings.HasPrefix(diffLine, "\\ No newline") {
				if lastLineWasSkipped {
					continue
				}
				discardLinePatchString.WriteString(diffLine)
				discardLinePatchString.WriteString("\n")
				continue
			}
			// Skip "new file mode" and "deleted file mode" headers
			if !isHunkLine && (strings.HasPrefix(diffLine, "new file mode") || strings.HasPrefix(diffLine, "deleted file mode")) {
				continue
			}
			// Transform /dev/null paths for newly added files
			// For discarding from the worktree, we need --- a/file, not --- /dev/null
			if !isHunkLine && strings.HasPrefix(diffLine, "--- /dev/null") {
				discardLinePatchString.WriteString("--- ")
				discardLinePatchString.WriteString(patchHeaderFilePathName("a/", filePathName))
				discardLinePatchString.WriteString("\n")
				lastLineWasSkipped = false
				continue
			}
			// Transform /dev/null paths for deleted files
			// For discarding deletions, we might need +++ b/file instead of +++ /dev/null
			if !isHunkLine && strings.HasPrefix(diffLine, "+++ /dev/null") {
				discardLinePatchString.WriteString("+++ ")
				discardLinePatchString.WriteString(patchHeaderFilePathName("b/", filePathName))
				discardLinePatchString.WriteString("\n")
				lastLineWasSkipped = false
				continue
			}

			// TARGET LINE: Swap the operator to reverse the change
			if index == actualDiscardLineIndex {
				if utf8.RuneCountInString(diffLine) > 1 {
					if isHunkLine && strings.HasPrefix(diffLine, "-") {
						// Undoing a deletion means adding it back
						discardLinePatchString.WriteString("+")
						discardLinePatchString.WriteString(diffLine[1:])
						discardLinePatchString.WriteString("\n")
					} else if isHunkLine && strings.HasPrefix(diffLine, "+") {
						// Undoing an addition means removing it
						discardLinePatchString.WriteString("-")
						discardLinePatchString.WriteString(diffLine[1:])
						discardLinePatchString.WriteString("\n")
					} else {
						discardLinePatchString.WriteString(diffLine)
						discardLinePatchString.WriteString("\n")
					}
				} else {
					// Handle empty lines with just the +/- operator
					if isHunkLine && strings.HasPrefix(diffLine, "-") {
						discardLinePatchString.WriteString("+\n")
					} else if isHunkLine && strings.HasPrefix(diffLine, "+") {
						discardLinePatchString.WriteString("-\n")
					} else {
						discardLinePatchString.WriteString(" \n")
					}
				}
				lastLineWasSkipped = false
			} else {
				// OTHER LINES in the chunk: We "normalize" them so the patch only targets our line.
				if isHunkLine && strings.HasPrefix(diffLine, "+") {
					// Convert addition to context: this line is already in the file/index, so
					// for the patch to apply, it should be treated as existing context.
					if utf8.RuneCountInString(diffLine) > 1 {
						discardLinePatchString.WriteString(" ")
						discardLinePatchString.WriteString(diffLine[1:])
						discardLinePatchString.WriteString("\n")
					} else {
						discardLinePatchString.WriteString(" \n")
					}
					lastLineWasSkipped = false
				} else if isHunkLine && strings.HasPrefix(diffLine, "-") {
					// Skip deletion: this line is already gone in the file/index, so it
					// doesn't exist to be used as context or modified.
					lastLineWasSkipped = true
					continue
				} else {
					// Keep existing context lines (including ---, +++, diff, index, @@) as is.
					discardLinePatchString.WriteString(diffLine)
					discardLinePatchString.WriteString("\n")
					lastLineWasSkipped = false
				}
			}
		} else {
			discardLinePatchString.WriteString("\n")
			lastLineWasSkipped = false
		}
	}

	return discardLinePatchString.String()
}

// ------------------------------------
//
//	Return the index of the first hunk header ("@@ ...") in a diff, or len(lines) if there is none.
//	Lines after it are hunk lines (context, additions, deletions, "\ No newline" markers).
//
// ------------------------------------
func diffHunkStartIndex(lines []string) int {
	for index, line := range lines {
		if strings.HasPrefix(line, "@@") {
			return index
		}
	}
	return len(lines)
}
