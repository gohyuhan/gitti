package git

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/logging"
)

var hunkHeaderRegex = regexp.MustCompile(`^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@`)

// patchLine is one line of a hunk without its newline.
type patchLine struct {
	operation byte // ' ' (unchanged), '-' (removed) or '+' (added)
	text      string
	noNewline bool // git's "\ No newline at end of file" follows it: the last line of a file that does not end in a newline
}

// ------------------------------------
//
//	Build a patch that applies only the change at diffLines[target], a "+" or "-" line of the
//	diff of one file (without colors).
//
//	With undo false the patch applies to the old side of the diff and makes the change; with
//	undo true it applies to the new side and takes the change back. The other changes of the
//	hunk become unchanged lines where the patched side has them, and are left out where it
//	does not.
//
// ------------------------------------
func buildLinePatch(diffLines []string, target int, filePathName string, undo bool) (string, error) {
	hunkIndex := target
	for hunkIndex >= 0 && hunkIndex < len(diffLines) && !strings.HasPrefix(diffLines[hunkIndex], "@@") {
		hunkIndex--
	}
	if hunkIndex < 0 || hunkIndex >= len(diffLines) {
		return "", fmt.Errorf("line %d is not inside a change block", target)
	}
	header := hunkHeaderRegex.FindStringSubmatch(diffLines[hunkIndex])
	if header == nil {
		return "", fmt.Errorf("cannot read the change block header %q", diffLines[hunkIndex])
	}
	startLine, _ := strconv.Atoi(header[1])
	if undo {
		startLine, _ = strconv.Atoi(header[2])
	}

	lines, targetFound := selectPatchLines(diffLines, hunkIndex, target, undo)
	if !targetFound {
		return "", fmt.Errorf("line %d is not a change", target)
	}

	oldCount, newCount := 0, 0
	lastOld, lastNew := -1, -1
	for index, line := range lines {
		if line.operation != '+' {
			oldCount++
			lastOld = index
		}
		if line.operation != '-' {
			newCount++
			lastNew = index
		}
	}

	var hunk strings.Builder
	writeLine := func(operation byte, text string, noNewline bool) {
		hunk.WriteByte(operation)
		hunk.WriteString(text)
		hunk.WriteByte('\n')
		if noNewline {
			hunk.WriteString("\\ No newline at end of file\n")
		}
	}
	for index, line := range lines {
		// only the last line of a file can miss its newline
		noNewlineOld := line.noNewline && index == lastOld
		noNewlineNew := line.noNewline && index == lastNew
		switch {
		case line.operation == '-':
			writeLine('-', line.text, noNewlineOld)
		case line.operation == '+':
			writeLine('+', line.text, noNewlineNew)
		case noNewlineOld != noNewlineNew:
			// an unchanged line that is no longer the last one gets its newline
			writeLine('-', line.text, noNewlineOld)
			writeLine('+', line.text, noNewlineNew)
		default:
			writeLine(' ', line.text, noNewlineOld)
		}
	}

	oldStart, newStart := startLine, startLine
	if oldCount == 0 {
		newStart++
	} else if newCount == 0 {
		newStart--
	}

	var patch strings.Builder
	fmt.Fprintf(&patch, "diff --git %s %s\n", QuoteFilePathName("a/"+filePathName), QuoteFilePathName("b/"+filePathName))
	oldPath := patchHeaderFilePathName("a/", filePathName)
	if mode := createdFileMode(diffLines[:hunkIndex], undo); mode != "" {
		fmt.Fprintf(&patch, "new file mode %s\n", mode)
		oldPath = "/dev/null"
	}
	fmt.Fprintf(&patch, "--- %s\n+++ %s\n", oldPath, patchHeaderFilePathName("b/", filePathName))
	fmt.Fprintf(&patch, "@@ -%d,%d +%d,%d @@\n", oldStart, oldCount, newStart, newCount)
	patch.WriteString(hunk.String())
	return patch.String(), nil
}

// ------------------------------------
//
//	Return the lines of the hunk at hunkIndex that a patch for the change at target needs, and
//	whether target is a change of that hunk
//
// ------------------------------------
func selectPatchLines(diffLines []string, hunkIndex int, target int, undo bool) ([]patchLine, bool) {
	keptChange, flippedTarget := byte('-'), map[byte]byte{'+': '+', '-': '-'}
	if undo {
		keptChange, flippedTarget = '+', map[byte]byte{'+': '-', '-': '+'}
	}

	var lines []patchLine
	targetFound := false
	lastLineKept := false
	for index := hunkIndex + 1; index < len(diffLines); index++ {
		diffLine := diffLines[index]
		if diffLine == "" {
			diffLine = " " // git leaves out the space of an empty unchanged line with diff.suppressBlankEmpty
		}
		operation, text := diffLine[0], diffLine[1:]
		switch operation {
		case '\\':
			if lastLineKept {
				lines[len(lines)-1].noNewline = true
			}
			continue
		case ' ', '+', '-':
		default:
			return lines, targetFound // the next hunk or file
		}

		lastLineKept = true
		switch {
		case index == target && operation != ' ':
			targetFound = true
			lines = append(lines, patchLine{operation: flippedTarget[operation], text: text})
		case operation == ' ' || operation == keptChange:
			lines = append(lines, patchLine{operation: ' ', text: text})
		default:
			lastLineKept = false
		}
	}
	return lines, targetFound
}

// ------------------------------------
//
//	Return the mode of the file a patch has to create, or "" when the side it applies to has the file
//
// ------------------------------------
func createdFileMode(headerLines []string, undo bool) string {
	missingFilePrefix := "new file mode "
	if undo {
		missingFilePrefix = "deleted file mode "
	}
	for index := len(headerLines) - 1; index >= 0; index-- {
		if mode, isMissing := strings.CutPrefix(headerLines[index], missingFilePrefix); isMissing {
			return strings.TrimSpace(mode)
		}
		if strings.HasPrefix(headerLines[index], "diff --git ") {
			break
		}
	}
	return ""
}

// ------------------------------------
//
//	Apply the change at diffLines[target] to the index (cached) or to the file, or take it back
//	(undo), then refresh the file statuses. The caller holds the git process lock.
//
// ------------------------------------
func (gf *GitFiles) applyLineChange(operationType string, filePathName string, diffLines []string, target int, undo bool, cached bool) {
	patch, err := buildLinePatch(diffLines, target, filePathName, undo)
	if err != nil {
		gf.logging.RegisterNewLog(operationType, "", logging.WARN, err.Error(), false)
		return
	}

	gitArgs := []string{"apply", "--whitespace=nowarn", "-"}
	if cached {
		gitArgs = []string{"apply", "--cached", "--whitespace=nowarn", "-"}
	}
	applyCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	applyCmdExecutor.Stdin = strings.NewReader(patch)
	output, err := applyCmdExecutor.CombinedOutput()
	gf.logging.RegisterNewLog(operationType, strings.Join(gitArgs, " "), logging.INFO, "", true)
	if err != nil {
		gf.logging.RegisterNewLog(operationType, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s: %s", operationType, err.Error(), strings.TrimSpace(string(output))), true)
	}

	gf.GetGitFilesStatus()
	gf.updateChannel <- GIT_EDIT_LINE_DETAILS_AND_FILES_UPDATE
}

// ------------------------------------
//
//	Stage the change at stageLineIndex; diffContentStringArray starts at startFromIndex
//
// ------------------------------------
func (gf *GitFiles) StageLine(filePathName string, diffContentStringArray []string, startFromIndex int, stageLineIndex int) {
	if !gf.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer gf.gitProcessLock.ReleaseGitOpsLock()

	if _, fileIndexExist := gf.fileStatusByPath(filePathName); fileIndexExist {
		gf.applyLineChange(logging.STAGE_LINE_OPS, filePathName, diffContentStringArray, stageLineIndex-startFromIndex, false, true)
	}
}

// ------------------------------------
//
//	Unstage the change at unStageLineIndex; diffContentStringArray starts at startFromIndex
//
// ------------------------------------
func (gf *GitFiles) UnstageLine(filePathName string, diffContentStringArray []string, startFromIndex int, unStageLineIndex int) {
	if !gf.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer gf.gitProcessLock.ReleaseGitOpsLock()

	file, fileIndexExist := gf.fileStatusByPath(filePathName)
	if !fileIndexExist {
		return
	}
	if file.IndexState == "?" && file.WorkTree == "?" {
		gf.logging.RegisterNewLog(logging.UNSTAGE_LINE_OPS, "", logging.WARN, "Selected file is not tracked", false)
		return
	}
	gf.applyLineChange(logging.UNSTAGE_LINE_OPS, filePathName, diffContentStringArray, unStageLineIndex-startFromIndex, true, true)
}

// ------------------------------------
//
//	Take back the change at discardLineIndex, in the index (stageStatus STAGE) or in the file
//	(stageStatus UNSTAGE); diffContentStringArray starts at startFromIndex
//
// ------------------------------------
func (gf *GitFiles) GitDiscardFileLineChange(filePathName string, diffContentStringArray []string, startFromIndex int, discardLineIndex int, stageStatus string) {
	if !gf.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer gf.gitProcessLock.ReleaseGitOpsLock()

	if _, fileIndexExist := gf.fileStatusByPath(filePathName); fileIndexExist {
		gf.applyLineChange(logging.DISCARD_LINE_CHANGES_OPS, filePathName, diffContentStringArray, discardLineIndex-startFromIndex, true, stageStatus == STAGE)
	}
}
