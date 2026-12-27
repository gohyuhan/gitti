package git

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
)

// ------------------------------------
//
//	Parse raw git command output bytes into a clean string array, filtering out empty results
//
// ------------------------------------
func processGeneralGitOpsOutputIntoStringArray(dirtyGitOutput []byte) []string {
	var cleanedStringArray []string
	cleanedStringArray = strings.Split(strings.TrimSpace(string(dirtyGitOutput)), "\n")

	if len(cleanedStringArray) == 1 && cleanedStringArray[0] == "" {
		return []string{}
	}

	return cleanedStringArray
}

// ------------------------------------
//
//	Like processGeneralGitOpsOutputIntoStringArray, for git operation output shown in a popup:
//	progress updates such as "Rebasing (1/3)\rRebasing (2/3)\r..." are collapsed to what a
//	terminal would show (the text after the last carriage return), since a raw "\r" moves the
//	cursor and breaks the popup layout. Not for diffs, whose lines must stay byte-exact.
//
// ------------------------------------
func processGitOpsOutputForDisplay(dirtyGitOutput []byte) []string {
	lines := processGeneralGitOpsOutputIntoStringArray(dirtyGitOutput)
	displayLines := make([]string, 0, len(lines))
	for _, line := range lines {
		// git pairs "\r" progress with "\x1b[K" (erase to end of line); neither belongs in a popup
		line = strings.ReplaceAll(strings.TrimRight(line, "\r"), "\x1b[K", "")
		if lastCarriageReturn := strings.LastIndex(line, "\r"); lastCarriageReturn >= 0 {
			line = line[lastCarriageReturn+1:]
		}
		displayLines = append(displayLines, line)
	}
	return displayLines
}

// ------------------------------------
//
//	Parse raw bytes into a clean string array, split on the given seperator, returning empty slice when there is no content
//
// ------------------------------------
func processOutputIntoStringArrayWithCustomSeperator(dirtyGitOutput []byte, seperator string) []string {
	var cleanedStringArray []string
	// Trim only NUL so NUL-delimited (-z) output does not leave a trailing empty record/field
	// from the final separator; whitespace is kept because -z paths may start or end with a space
	cleanedStringArray = strings.Split(strings.Trim(string(dirtyGitOutput), "\x00"), seperator)

	if len(cleanedStringArray) == 1 && cleanedStringArray[0] == "" {
		return []string{}
	}

	return cleanedStringArray
}

// ------------------------------------
//
//	Custom bufio split function that splits on both carriage return and newline,
//	preserving \r in the token while stripping \n for proper git progress stream handling
//
// ------------------------------------
func splitOnCarriageReturnOrNewline(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}

	// Find the first delimiter.
	if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
		// Check which delimiter we found.
		if data[i] == '\r' {
			// It's a carriage return. Return the token *including* the \r.
			return i + 1, data[0 : i+1], nil
		}
		// It's a newline. Return the token *excluding* the \n.
		return i + 1, data[0:i], nil
	}

	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}

// ------------------------------------
//
//	Process streaming git output, handling CR-based line replacements for progress displays
//
// ------------------------------------
func handleProgressOutputStream(cursorIndex int, scanner *bufio.Scanner, outputArray []string) (int, []string) {
	// line counter was to determine when a line end with \r,
	// we should replace the latest line in the array or append because this is a new line
	line := scanner.Text()
	isReplaceLine := strings.HasSuffix(line, "\r")
	// git pairs "\r" progress with "\x1b[K" (erase to end of line); it does not belong in a popup
	lineContent := strings.ReplaceAll(strings.TrimRight(line, "\r"), "\x1b[K", "")

	// if the cursor is larger or equal then the output array, append into the output outputArray
	// if not replace the latest itme in the array
	if cursorIndex >= len(outputArray) {
		outputArray = append(outputArray, lineContent)
	} else {
		// Otherwise, update the line the cursor is pointing to.
		outputArray[cursorIndex] = lineContent
	}

	// if it was not a replace string line, increment the cursorindex
	if !isReplaceLine {
		return cursorIndex + 1, outputArray
	}

	return cursorIndex, outputArray
}

// ------------------------------------
//
//	check if the format for git remote is correct and valid
//
// ------------------------------------
func isValidGitRemoteURL(remote string) bool {
	// callers pass the trimmed value they store; surrounding whitespace is never valid
	if remote == "" || remote != strings.TrimSpace(remote) {
		return false
	}
	// a leading "-" would be read as an option, and ext::/fd:: run commands or use raw fds
	lowerRemote := strings.ToLower(remote)
	if strings.HasPrefix(remote, "-") || strings.HasPrefix(lowerRemote, "ext::") || strings.HasPrefix(lowerRemote, "fd::") {
		return false
	}

	// URL style: https://, http://, ssh://, git://, file://, or any <transport>://
	if scheme, rest, found := strings.Cut(remote, "://"); found {
		if !regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*$`).MatchString(scheme) || rest == "" {
			return false
		}
		parsedURL, err := url.Parse(remote)
		if err != nil {
			return false
		}
		// file:///path has no host; every network transport needs one
		return strings.EqualFold(scheme, "file") || parsedURL.Host != ""
	}

	// local path: /srv/repo.git, ./repo, ../repo, ~/repo, C:\repo or C:/repo
	if strings.HasPrefix(remote, "/") || strings.HasPrefix(remote, "./") || strings.HasPrefix(remote, "../") ||
		strings.HasPrefix(remote, "~") || strings.HasPrefix(remote, `.\`) || strings.HasPrefix(remote, `..\`) ||
		regexp.MustCompile(`^[A-Za-z]:[\\/]`).MatchString(remote) {
		return true
	}

	// scp-like SSH style: [user@]host:path (e.g. git@github.com:user/repo.git, host:repo, git@host:~user/repo)
	scpPattern := `^([^@/:\s]+@)?[^@/:\s]+:[^\s].*$`
	matched, _ := regexp.MatchString(scpPattern, remote)
	return matched
}

// ------------------------------------
//
//	Related to Git Init
//
// ------------------------------------
func GitInit(repoPath string, initBranchName string) {
	initGitArgs := []string{"init"}

	initCmd := executor.GittiCmdExecutor.RunGitCmd(initGitArgs, false)
	_, initErr := initCmd.Output()
	if initErr != nil {
		fmt.Printf("[GIT INIT ERROR]: %v", initErr)
		os.Exit(1)
	}

	// set the branch
	checkoutBranchGitArgs := []string{"checkout", "-b", initBranchName}

	checkoutBranchCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(checkoutBranchGitArgs, false)
	_, checkoutBranchErr := checkoutBranchCmdExecutor.Output()
	if checkoutBranchErr != nil {
		fmt.Printf("[GIT INIT ERROR]: %v", checkoutBranchErr)
		os.Exit(1)
	}
}

// ------------------------------------
//
//	Return a name for the branch that git cannot take for a tag. git prefers the tag when a tag
//	and a branch share a name, so the full ref name is returned then; otherwise branchName itself.
//
// ------------------------------------
func branchRevision(branchName string) string {
	refExists := func(ref string) bool {
		return executor.GittiCmdExecutor.RunGitCmd([]string{"show-ref", "--verify", "--quiet", ref}, false).Run() == nil
	}
	if !refExists("refs/tags/" + branchName) {
		return branchName
	}
	for _, ref := range []string{"refs/heads/" + branchName, "refs/remotes/" + branchName} {
		if refExists(ref) {
			return ref
		}
	}
	return branchName
}

// ------------------------------------
//
//	Related to Git check upstream existence
//
// ------------------------------------
func hasUpStream() (string, bool) {
	gitArgs := []string{"rev-parse", "--abbrev-ref", "@{u}"}

	checkUpStreamCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	checkUpStreamOutput, checkUpStreamErr := checkUpStreamCmdExecutor.Output()
	if checkUpStreamErr != nil {
		return "", false
	}

	return strings.TrimSpace(string(checkUpStreamOutput)), true
}

// ------------------------------------
//
//	Related to return upstream with relevant icon
//
// ------------------------------------
func hasUpstreamWithIcon() (string, string, bool) {
	remoteIcon := "\ue702"
	upStream, upStreamExist := hasUpStream()
	if !upStreamExist {
		return remoteIcon, upStream, upStreamExist
	}

	upStreamRemoteName := strings.Split(upStream, "/")[0]
	gitArgs := []string{"remote", "get-url", upStreamRemoteName}
	getUpStreamUrlCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	getUpStreamUrlOutput, getUpStreamUrlErr := getUpStreamUrlCmdExecutor.Output()
	if getUpStreamUrlErr != nil {
		return remoteIcon, upStream, upStreamExist
	}

	parsedUpstreamUrl := strings.TrimSpace(string(getUpStreamUrlOutput))
	if strings.Contains(parsedUpstreamUrl, "github.com") {
		remoteIcon = "\uea84"
	} else if strings.Contains(parsedUpstreamUrl, "gitlab.com") {
		remoteIcon = "\ue7eb"
	} else if strings.Contains(parsedUpstreamUrl, "gitea.com") {
		remoteIcon = "\uf339"
	} else if strings.Contains(parsedUpstreamUrl, "bitbucket.org") {
		remoteIcon = "\ue703"
	} else if strings.Contains(parsedUpstreamUrl, "source.developers.google.com") {
		remoteIcon = "\ue7f0"
	} else if strings.Contains(parsedUpstreamUrl, "dev.azure.com") {
		remoteIcon = "\uebe8"
	}
	return remoteIcon, upStream, upStreamExist
}

// ------------------------------------
//
//	check if a file is in a conflict state
//
// ------------------------------------
func isFilesInConflictState(indexState string, workTree string) bool {
	combinedState := indexState + workTree
	if combinedState == "UU" ||
		combinedState == "AA" ||
		combinedState == "DD" ||
		combinedState == "UD" ||
		combinedState == "DU" ||
		combinedState == "AU" ||
		combinedState == "UA" {
		return true
	}
	return false
}

// ------------------------------------
//
//	Related to Git Fetch
//
// ------------------------------------
func gitFetch(gittiLogger *logging.GittiLogging, userTriggered bool) {
	gitArgs := []string{"fetch", "--prune"}
	if userTriggered {
		gittiLogger.RegisterNewLog(logging.FETCH_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
	}
	fetchCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	err := fetchCmdExecutor.Run()

	if err != nil && userTriggered {
		gittiLogger.RegisterNewLog(logging.FETCH_OPS, "", logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.FETCH_OPS, err.Error()), true)
	}
}

// ------------------------------------
//
//	checkIfFileExistWithinDotGitFolder verifies if a specific file (e.g., MERGE_HEAD) exists in the .git directory.
//	This is useful for determining the current state of the repository (e.g., merging, rebasing).
//
// ------------------------------------
func checkIfFileExistWithinDotGitFolder(absolutePath string, fileName string) bool {
	// Join the provided absolute path with the path returned by git to check existence.
	filePath := filepath.Join(absolutePath, fileName)
	_, err := os.Stat(filePath)
	if err == nil {
		return true // Path exists
	}
	return false
}

// ------------------------------------
//
//	Time ago
//
// ------------------------------------
func timeAgo(unixTsString string) string {
	ts, err := strconv.ParseInt(unixTsString, 10, 64)
	if err != nil {
		return i18n.LANGUAGEMAPPING.TimeAgoParseError
	}

	duration := time.Since(time.Unix(ts, 0))
	if duration < 0 {
		return i18n.LANGUAGEMAPPING.TimeAgoJustNow
	}

	switch {
	case duration < time.Minute:
		return fmt.Sprintf(i18n.LANGUAGEMAPPING.TimeAgoSeconds, int(duration.Seconds()))
	case duration < time.Hour:
		return fmt.Sprintf(i18n.LANGUAGEMAPPING.TimeAgoMinutes, int(duration.Minutes()))
	case duration < 24*time.Hour:
		return fmt.Sprintf(i18n.LANGUAGEMAPPING.TimeAgoHours, int(duration.Hours()))
	case duration < 30*24*time.Hour:
		return fmt.Sprintf(i18n.LANGUAGEMAPPING.TimeAgoDays, int(duration.Hours()/24))
	case duration < 365*24*time.Hour:
		return fmt.Sprintf(i18n.LANGUAGEMAPPING.TimeAgoMonths, int(duration.Hours()/(24*30)))
	default:
		return fmt.Sprintf(i18n.LANGUAGEMAPPING.TimeAgoYears, int(duration.Hours()/(24*365)))
	}
}

// ------------------------------------
//
//	Read a submodule git dir's config file and return its `core.worktree` value,
//	the working tree path of the submodule relative to that git dir
//
// ------------------------------------
func getSubmoduleWorktreePath(configPath string) (string, error) {
	f, err := os.Open(configPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	// Scan for the `worktree = <path>` entry under the config's [core] section
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "worktree = ") {
			worktreePath := strings.TrimSpace(strings.TrimPrefix(line, "worktree = "))
			if worktreePath == "" {
				return "", fmt.Errorf("empty worktree path in config: %s", configPath)
			}
			return worktreePath, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("worktree path not found in config: %s", configPath)
}

// ------------------------------------
//
//	Combined stdout/stderr of a streamed git command, read by a reader goroutine.
//	git writes to an OS pipe owned here; a relay copies it to the reader. When the reader is
//	detached (grace period over or cancel), the relay keeps draining the OS pipe until EOF
//	instead of closing it, so a background process started by a hook (e.g. `indexer &`) can
//	keep writing without being killed by SIGPIPE, while gitti stops waiting for it.
//
// ------------------------------------
type streamedOutput struct {
	osReader   *os.File
	osWriter   *os.File
	pipeReader *io.PipeReader
	pipeWriter *io.PipeWriter
	detached   atomic.Bool
}

// ------------------------------------
//
//	Wire a streamedOutput to cmd's stdout and stderr and start its relay.
//	The caller closes it if cmd.Start fails, otherwise waitForStreamedCmd finishes it.
//
// ------------------------------------
func streamedCmdPipe(cmd *exec.Cmd) (*streamedOutput, error) {
	osReader, osWriter, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	pipeReader, pipeWriter := io.Pipe()
	stream := &streamedOutput{osReader: osReader, osWriter: osWriter, pipeReader: pipeReader, pipeWriter: pipeWriter}
	cmd.Stdout = osWriter
	cmd.Stderr = osWriter

	go func() {
		buffer := make([]byte, 32*1024)
		for {
			n, readErr := stream.osReader.Read(buffer)
			if n > 0 && !stream.detached.Load() {
				if _, writeErr := stream.pipeWriter.Write(buffer[:n]); writeErr != nil {
					// the reader was detached while this write was pending; drain from now on
					stream.detached.Store(true)
				}
			}
			if readErr != nil {
				break
			}
		}
		stream.osReader.Close()
		stream.pipeWriter.Close()
	}()
	return stream, nil
}

// Read returns the command output relayed so far, EOF once git (and anything holding the pipe) closed it or the reader was detached
func (stream *streamedOutput) Read(p []byte) (int, error) {
	return stream.pipeReader.Read(p)
}

// Close releases the pipe of a command that never started
func (stream *streamedOutput) Close() error {
	stream.osWriter.Close()
	stream.detach()
	return nil
}

// detach ends the reader's stream with EOF while the relay keeps draining the OS pipe
func (stream *streamedOutput) detach() {
	stream.detached.Store(true)
	stream.pipeWriter.Close()
}

// ------------------------------------
//
//	Wait for a command started with streamedCmdPipe whose reader goroutine is tracked by wg.
//	git is reaped first, then our copy of the write end is closed so the reader gets EOF once
//	everything git wrote was relayed. If a hook's background process still holds the pipe,
//	the reader only gets a short grace period (or until cancel) before it is detached.
//
// ------------------------------------
func waitForStreamedCmd(ctx context.Context, cmd *exec.Cmd, wg *sync.WaitGroup, stream *streamedOutput) error {
	waitErr := cmd.Wait()
	stream.osWriter.Close()

	readerDone := make(chan struct{})
	go func() {
		wg.Wait()
		close(readerDone)
	}()
	select {
	case <-readerDone:
	case <-ctx.Done():
	case <-time.After(STREAMED_OUTPUT_DRAIN_GRACE_PERIOD):
	}
	stream.detach()
	<-readerDone
	return waitErr
}

// ------------------------------------
//
//	Report whether HEAD points at a branch that has no commit yet (new repo or orphan branch)
//
// ------------------------------------
func isCurrentBranchUnborn() bool {
	if executor.GittiCmdExecutor.RunGitCmd([]string{"rev-parse", "-q", "--verify", "HEAD"}, false).Run() == nil {
		return false
	}
	return executor.GittiCmdExecutor.RunGitCmd([]string{"symbolic-ref", "-q", "HEAD"}, false).Run() == nil
}

// ------------------------------------
//
//	Wrap a split function so one over-long line cannot end the stream: a line longer than
//	maxLength bytes is shown cut at maxLength (on a UTF-8 boundary) followed by "…", the rest
//	of that line is skipped up to its delimiter, and the lines after it come through as usual.
//	A trailing "\r" is kept, so a long progress line still replaces its row instead of adding one.
//
// ------------------------------------
func limitTokenLength(split bufio.SplitFunc, maxLength int) bufio.SplitFunc {
	// the shortened start of a line longer than the buffer, held until its end (and so its
	// line ending) is known
	var pendingLongLine []byte
	return func(data []byte, atEOF bool) (int, []byte, error) {
		advance, token, err := split(data, atEOF)
		if err != nil {
			return advance, token, err
		}
		if advance > 0 || token != nil {
			if pendingLongLine != nil {
				// the tail of the long line: emit its shortened start with the tail's line ending
				shortened := pendingLongLine
				pendingLongLine = nil
				if bytes.HasSuffix(token, []byte("\r")) {
					shortened = append(shortened, '\r')
				}
				return advance, shortened, nil
			}
			if len(token) > maxLength {
				lineEnding := []byte{}
				if bytes.HasSuffix(token, []byte("\r")) {
					lineEnding = []byte("\r")
				}
				token = append(truncateLongLine(token, maxLength), lineEnding...)
			}
			return advance, token, nil
		}
		if atEOF && pendingLongLine != nil && len(data) == 0 {
			shortened := pendingLongLine
			pendingLongLine = nil
			return 0, shortened, bufio.ErrFinalToken
		}
		if len(data) >= maxLength {
			// no delimiter within maxLength bytes: keep the start, drop the rest until the delimiter
			if pendingLongLine == nil {
				pendingLongLine = truncateLongLine(data, maxLength)
			}
			return len(data), nil, nil
		}
		return 0, nil, nil
	}
}

// ------------------------------------
//
//	Copy the first maxLength bytes of line (backing off to a UTF-8 rune start) and append "…"
//
// ------------------------------------
func truncateLongLine(line []byte, maxLength int) []byte {
	cut := min(maxLength, len(line))
	for cut > 0 && cut < len(line) && !utf8.RuneStart(line[cut]) {
		cut--
	}
	truncated := make([]byte, 0, cut+len("…")+1)
	truncated = append(truncated, line[:cut]...)
	return append(truncated, "…"...)
}
