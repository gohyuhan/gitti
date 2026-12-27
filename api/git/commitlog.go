package git

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/logging"
)

// represent the info of commit that got cherry picked
type CherryPickedCommitLog struct {
	Hash                 string
	Message              string
	Author               string
	FromBranch           string
	UserSelectedSequence int
}

// Commit represents a single git commit with all necessary graph information
type CommitLog struct {
	Hash         string
	Parents      []string
	Message      string
	Author       string
	LaneCharInfo []Cell
	ColorID      int
}

type GitCommitLog struct {
	gitCommitLogOutput   []CommitLog
	gitCommitLogOutputMu sync.RWMutex
	updateChannel        chan string
	maxCommitLogCount    string
	gitProcessLock       *GitProcessLock
	logging              *logging.GittiLogging
}

type CommitHashParentInfo struct {
	ParentCommitHash    string
	ParentCommitMessage string
	ParentOrder         int
}

type CommitTouchedFile struct {
	Status       string // "M", "A", "D", "R", etc.
	FilePathname string
	OldPathname  string // for renames
}

// ------------------------------------
//
//	Init Git Commit Log
//
// ------------------------------------
func InitGitCommitLog(updateChannel chan string, gitProcessLock *GitProcessLock, maxCommitLogCountInt int, logging *logging.GittiLogging) *GitCommitLog {
	maxCommitLogCount := strconv.Itoa(maxCommitLogCountInt)
	gitCommitLog := GitCommitLog{
		gitCommitLogOutput: make([]CommitLog, 0),
		gitProcessLock:     gitProcessLock,
		updateChannel:      updateChannel,
		maxCommitLogCount:  maxCommitLogCount,
		logging:            logging,
	}
	return &gitCommitLog
}

// ------------------------------------
//
//	Return commit log output
//
// ------------------------------------
func (gCL *GitCommitLog) GitCommitLogOutput() []CommitLog {
	gCL.gitCommitLogOutputMu.RLock()
	defer gCL.gitCommitLogOutputMu.RUnlock()
	copied := make([]CommitLog, len(gCL.gitCommitLogOutput))
	copy(copied, gCL.gitCommitLogOutput)
	return copied
}

// ------------------------------------
//
//	Get the Commit log
//
// ------------------------------------
func (gCL *GitCommitLog) GetCommitLogs() {
	// 1. Prepare git command
	gitArgs := []string{
		"log",
		"--no-show-signature",
		"--topo-order",
		"--no-decorate",
		"--no-notes",
		"--pretty=format:%H%x00%P%x00%s%x00%an",
		"-n", gCL.maxCommitLogCount,
		"--",
	}

	cmd := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	// Use pipe to process line-by-line to avoid loading entire history into memory
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		gCL.logging.RegisterNewLog(logging.COMMIT_LOG_OPS, "", logging.ERROR, fmt.Sprintf("[PIPE ERROR]: %s", err.Error()), false)
		return
	}

	if err := cmd.Start(); err != nil {
		gCL.logging.RegisterNewLog(logging.COMMIT_LOG_OPS, "", logging.ERROR, fmt.Sprintf("[START ERROR]: %s", err.Error()), false)
		return
	}

	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	renderer := NewGraphRenderer()
	gitCommitLogOutput := make([]CommitLog, 0)
	// 2. Process Commits
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, SEPARATOR, 4)
		if len(parts) < 4 {
			continue
		}

		// Parse commit
		cL := CommitLog{
			Hash:    parts[0],
			Message: parts[2],
			Author:  parts[3],
		}
		if utf8.RuneCountInString(parts[1]) > 0 {
			cL.Parents = strings.Fields(parts[1])
		}

		// 3. Render
		// The renderer returns the commit lane string
		laneCharInfo, colorID := renderer.RenderCommit(cL)

		cL.LaneCharInfo = laneCharInfo
		cL.ColorID = colorID
		gitCommitLogOutput = append(gitCommitLogOutput, cL)
	}
	// drain whatever the scanner left (e.g. on a scan error) so git can exit, then reap it
	io.Copy(io.Discard, stdout)
	// an unborn branch (new repo or orphan) has no log, git exits 128 there on every refresh;
	// any other failure (e.g. a corrupt HEAD) is still logged
	if waitErr := cmd.Wait(); waitErr != nil && !isCurrentBranchUnborn() {
		gCL.logging.RegisterNewLog(logging.COMMIT_LOG_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.COMMIT_LOG_OPS, waitErr.Error()), false)
	}

	gCL.gitCommitLogOutputMu.Lock()
	gCL.gitCommitLogOutput = gitCommitLogOutput
	gCL.gitCommitLogOutputMu.Unlock()
}

// ------------------------------------
//
//	Render one commit graph line using stable-color dense-packing lane logic
//
// ------------------------------------
//
// Algorithm Overview: "Stable-Color Dense-Packing"
// ------------------------------------------------
//  1. One Line Per Commit: We draw exactly one line of text for this commit.
//  2. Dense Packing: We do not leave holes in the lane list. If a branch dies (merges),
//     branches to its right "snap" to the left immediately on the next line.
//  3. Stable Colors: To make this "snap" less confusing, branches keep their assigned
//     color even if they move to a different column index.

// --- Graph Renderer ---

// Cell represents a single character in the terminal output grid.
type Cell struct {
	Char    rune
	ColorID int
}

// Lane represents a persistent branch in the graph.
// Important: The ColorID serves as the unique identifier for visual continuity.
type Lane struct {
	Hash    string
	ColorID int
}

type GraphRenderer struct {
	// currentLanes tracks the state of branches at the CURRENT print line.
	// It is "Dense", meaning there are no empty gaps/nil entries.
	currentLanes []Lane
}

// ------------------------------------
//
//	Create a new GraphRenderer for rendering commit lane visualization
//
// ------------------------------------
func NewGraphRenderer() *GraphRenderer {
	return &GraphRenderer{
		currentLanes: make([]Lane, 0),
	}
}

// ------------------------------------
//
//	Render the Commit Lane graph line
//
// ------------------------------------
func (g *GraphRenderer) RenderCommit(cL CommitLog) ([]Cell, int) {
	// -- Step 1: Identify the Commit's Lane --
	// Find which existing lane this commit belongs to.

	commitLaneIdx := -1
	var commitLane Lane

	for i, l := range g.currentLanes {
		if l.Hash == cL.Hash {
			commitLaneIdx = i
			commitLane = l
			break
		}
	}

	// Case: New Tip (Root or independent branch start)
	// If the commit isn't in our tracked lanes, it's a new starting point.
	if commitLaneIdx == -1 {
		// Create a new Lane identity.
		commitLane = Lane{
			Hash:    cL.Hash,
			ColorID: len(g.currentLanes),
		}

		// Append to the rightmost side (Visual preference).
		commitLaneIdx = len(g.currentLanes)
		g.currentLanes = append(g.currentLanes, commitLane)
	}

	// -- Step 2: Plan the Next State (Evolution) --
	// We determine what the lanes will look like for the NEXT commit.
	// This involves:
	// 1. Removing lanes that merge into this commit (they die here). (branching out)
	// 2. Updating the current lane to point to its First Parent.
	// 3. Creating NEW lanes for any additional parents (Forks). (merging in)

	// Identify "Incoming Merges"
	// These are OTHER lanes that point to THIS commit. They will be drawn joining in.
	var incomingMergeIndices []int
	for i, l := range g.currentLanes {
		if i != commitLaneIdx && l.Hash == cL.Hash {
			incomingMergeIndices = append(incomingMergeIndices, i)
		}
	}

	// Build 'nextLanes' (The state for the next iteration).
	// We rebuild this list from scratch to ensure it remains Dense (no gaps).
	var nextLanes []Lane

	// Track where forks need to connect to.
	// Map: ParentIndex (0, 1..) -> Destination Column Index in nextLanes
	forkDestinations := make(map[int]int)

	parents := cL.Parents

	// Iterate through CURRENT lanes to decide their fate.
	for i, l := range g.currentLanes {
		if i == commitLaneIdx {
			// This is the Active Lane for the current commit.
			if len(parents) > 0 {
				// Continuation: The lane continues to Parent 0.
				// It keeps the same ColorID.
				p0Lane := Lane{
					Hash:    parents[0],
					ColorID: commitLane.ColorID,
				}

				// Add to next state
				newIdx := len(nextLanes)
				nextLanes = append(nextLanes, p0Lane)

				// Parent 0 is the "Straight" continuation
				forkDestinations[0] = newIdx
			} else {
				// No parents (Root Commit of repo).
				// The lane ends here. We do NOT add it to nextLanes.
			}
		} else {
			// Check if this lane is merging INTO us.
			isMerge := false
			if slices.Contains(incomingMergeIndices, i) {
				isMerge = true
			}

			if isMerge {
				// It merges here. It dies.
				// clearly visually indicated by a '┘' or '└' connector later.
				// Do NOT add to nextLanes.
			} else {
				// Independent lane (Pass-Through).
				// It just carries over to the next state, keeping its ColorID.
				nextLanes = append(nextLanes, l)
			}
		}
	}

	// Handle Forks (Parents 1..N)
	// These are new branches splitting off from this commit.
	if len(parents) > 1 {
		for pIn := 1; pIn < len(parents); pIn++ {
			pHash := parents[pIn]

			// Start a NEW Lane with a NEW ColorID
			newLane := Lane{
				Hash:    pHash,
				ColorID: len(nextLanes),
			}

			// Append to the list
			newIdx := len(nextLanes)
			nextLanes = append(nextLanes, newLane)
			forkDestinations[pIn] = newIdx
		}
	}

	// -- Step 3: Draw the Current Line --
	// We render the visual connections based on the CURRENT state indices.
	// Use 2 characters per lane width: "| " or "* " etc.

	// Calculate Grid Width
	// We need enough space to draw the current lanes AND any connectors to new forks.
	// Since we only simply append forks, the max width is determined by `nextLanes`.
	maxWidth := max(len(nextLanes), len(g.currentLanes))

	lineLen := maxWidth * 2
	cells := make([]Cell, lineLen+1) // +1 buffer
	// Initialize with empty
	for k := range cells {
		cells[k] = Cell{Char: ' ', ColorID: -1}
	}

	// Helper to set a character at a specific visual index
	setChar := func(idx int, r rune, colorID int) {
		if idx >= 0 && idx < len(cells) {
			cells[idx] = Cell{Char: r, ColorID: colorID}
		}
	}

	// Helper to draw horizontal lines '─'
	drawHorizontal := func(srcIdx, destIdx int, colorID int) {
		// Convert logical indices directly to visual indices (x2)
		start := srcIdx * 2
		end := destIdx * 2

		// Ensure Start < End for loop
		if start > end {
			start, end = end, start
			start += 1 // Adjust bounds to not overwrite the corner characters
			end -= 1
		} else {
			start += 1
			end -= 1
		}

		for k := start; k <= end; k++ {
			// Protection: Don't overwrite any existing character (Pipes, Diagonals, Nodes)
			if cells[k].Char != ' ' {
				continue
			}
			cells[k] = Cell{Char: '─', ColorID: colorID}
		}
	}

	// Drawing Layer 1: Vertical Pipes (Pass-Throughs)
	// These are lanes that are NOT the current commit and NOT merging in.
	checkedNextLanesIndices := make(map[int]bool)
	for i := range g.currentLanes {
		if i == commitLaneIdx {
			continue
		} // Skip active lane (it gets a Node *)

		// Check if it's a merge source
		isMerge := false
		if slices.Contains(incomingMergeIndices, i) {
			isMerge = true
		}

		if isMerge {
			continue
		} // Handled in Layer 2

		// It is a Pass-Through lane.
		// Determine which character to draw based on its Next Position.
		lane := g.currentLanes[i]

		// Find where this lane goes in nextLanes
		nextIdx := -1
		for j, nl := range nextLanes {
			if nl.ColorID == lane.ColorID && !checkedNextLanesIndices[j] {
				checkedNextLanesIndices[j] = true
				nextIdx = j
				break
			}
		}

		if nextIdx == -1 {
			// Should not happen for a pass-through (unless it dies unexpectedly),
			// but fallback to straight pipe.
			setChar(i*2, '│', lane.ColorID)
		} else if nextIdx < i {
			// Shifting Left: ↙
			// Visually points to the column it will occupy on the next line.
			setChar(i*2, '↙', lane.ColorID)
		} else if nextIdx > i {
			// Shifting Right: ↘
			setChar(i*2, '↘', lane.ColorID)
		} else {
			// Straight: │
			setChar(i*2, '│', lane.ColorID)
		}
	}

	// Drawing Layer 2: Incoming Merges (Other lanes joining THIS commit)
	for _, srcIdx := range incomingMergeIndices {
		// Draw Horizontal connection to the Commit Node
		drawHorizontal(srcIdx, commitLaneIdx, g.currentLanes[srcIdx].ColorID)

		// Draw the Corner
		cornerChar := '┘'
		if srcIdx < commitLaneIdx {
			cornerChar = '└'
		}
		setChar(srcIdx*2, cornerChar, g.currentLanes[srcIdx].ColorID)
	}

	// Drawing Layer 3: Forks (Commit splitting to new Parents)
	// We only draw explicit connectors for Parent 1..N.
	// Parent 0 is implicit (vertical flow).
	if len(parents) > 1 {
		for i := 1; i < len(parents); i++ {
			destIdx := forkDestinations[i] // Where this parent lands in nextLanes

			// Draw Horizontal connection
			drawHorizontal(commitLaneIdx, destIdx, commitLaneIdx)

			// Draw Corner at Destination
			cornerChar := '┐'
			if destIdx < commitLaneIdx {
				cornerChar = '┌'
			}
			setChar(destIdx*2, cornerChar, commitLaneIdx)
		}
	}

	// Drawing Layer 4: The Commit Node
	commitNodeIndicator := '●'
	if len(parents) > 1 {
		commitNodeIndicator = '◎' // Bullseye for merges
	}
	setChar(commitLaneIdx*2, commitNodeIndicator, commitLaneIdx)

	// Update State for next iteration ("Snap" happens here implicitly)
	g.currentLanes = nextLanes

	return cells, commitLaneIdx
}

// ------------------------------------
//
//	Retrieve the detailed diff or stat for a specific commit by its hash
//
// ------------------------------------
func (gCL *GitCommitLog) GitCommitLogDetail(ctx context.Context, commitHash string) []string {
	// core.quotePath=false: show non-ASCII paths as-is, like the files panel (display only)
	gitArgs := []string{"-c", "core.quotePath=false", "show", commitHash, "--root", "--stat", "-p"}

	cmdExecutor := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, true)
	gitOutput, err := cmdExecutor.Output()
	if err != nil {
		if ctx.Err() != nil {
			// This catches context.Canceled
			gCL.logging.RegisterNewLog(logging.COMMIT_LOG_DETAIL_OPS, strings.Join(gitArgs, " "), logging.WARN, fmt.Sprintf("[%s CANCELLED]: %s", logging.COMMIT_LOG_DETAIL_OPS, ctx.Err().Error()), true)
			return nil
		} else {
			gCL.logging.RegisterNewLog(logging.COMMIT_LOG_DETAIL_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.COMMIT_LOG_DETAIL_OPS, err.Error()), true)
			return nil
		}
	}

	commitChangesLine := processGeneralGitOpsOutputIntoStringArray(gitOutput)
	return commitChangesLine
}

// ------------------------------------
//
// # Commit cherry pick
//
// ------------------------------------
// GitCherryPick reports false when it did not run because another git operation holds the lock
func (gCL *GitCommitLog) GitCherryPick(cherryPickedCommitHashes []string) bool {
	if !gCL.gitProcessLock.CanProceedWithGitOps() {
		return false
	}
	defer gCL.gitProcessLock.ReleaseGitOpsLock()

	topoOrderedCherryPickedCommitHashes := gCL.topoOrderCherryPickedCommit(cherryPickedCommitHashes)
	gitArgs := []string{"cherry-pick"}
	gitArgs = append(gitArgs, topoOrderedCherryPickedCommitHashes...)

	cherryPickCmdExec := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	output, err := cherryPickCmdExec.CombinedOutput()
	gCL.logging.RegisterNewLog(logging.CHERRY_PICK_COMMIT_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
	if err != nil {
		gCL.logging.RegisterNewLog(logging.CHERRY_PICK_COMMIT_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s %s", logging.CHERRY_PICK_COMMIT_OPS, err.Error(), strings.TrimSpace(string(output))), true)
	}
	return true
}

// ------------------------------------
//
//	GitCherryPickWithSigning constructs the git cherry-pick command arguments for execution in the terminal.
//	This allows for interactive signing (e.g., GPG passphrase) by suspending the UI.
//
// ------------------------------------
func (gCL *GitCommitLog) GitCherryPickWithSigning(cherryPickedCommitHashes []string) []string {
	topoOrderedCherryPickedCommitHashes := gCL.topoOrderCherryPickedCommit(cherryPickedCommitHashes)
	gitArgs := []string{"cherry-pick"}
	gitArgs = append(gitArgs, topoOrderedCherryPickedCommitHashes...)
	return gitArgs
}

// ------------------------------------
//
//	Topologically order selected cherry-pick commits to reduce conflict risk for related commits;
//	unrelated commits remain in user-selected sequence
//
//	* an ancestor is always picked before its descendants; `rev-list --no-walk` cannot do this,
//	  it sorts by commit date and ignores --topo-order
//	* ancestry comes from a single `rev-list --parents` walk down to the selection's merge base,
//	  tracked as a bitmask of selected ancestors per commit, so ordering costs two git processes
//	* among commits that do not depend on each other the user's order is kept
//
// ------------------------------------
func (gCL *GitCommitLog) topoOrderCherryPickedCommit(cherryPickedCommitHashes []string) []string {
	// if the cherry picked commit hash is less than 1, we don't have to even order it;
	// the ancestry bitmask holds one bit per selected commit
	if len(cherryPickedCommitHashes) <= 1 || len(cherryPickedCommitHashes) > MAX_TOPO_ORDER_CHERRY_PICK_COMMITS {
		return cherryPickedCommitHashes
	}

	selectedBit := make(map[string]uint64, len(cherryPickedCommitHashes))
	for index, hash := range cherryPickedCommitHashes {
		selectedBit[hash] = 1 << uint(index)
	}

	// bound the walk by the merge base; unrelated histories have none and are walked fully
	mergeBaseArgs := append([]string{"merge-base", "--octopus"}, cherryPickedCommitHashes...)
	mergeBaseOutput, _ := executor.GittiCmdExecutor.RunGitCmd(mergeBaseArgs, false).Output()
	mergeBase := strings.TrimSpace(string(mergeBaseOutput))

	revListArgs := append([]string{"rev-list", "--topo-order", "--reverse", "--parents"}, cherryPickedCommitHashes...)
	if mergeBase != "" {
		revListArgs = append(revListArgs, "--not", mergeBase)
	}
	revListArgs = append(revListArgs, "--")
	revListOutput, revListErr := executor.GittiCmdExecutor.RunGitCmd(revListArgs, false).Output()
	if revListErr != nil {
		// will default to current cherry picked commit hashes sequencees by user
		return cherryPickedCommitHashes
	}

	// parents come before children, so each commit's mask is complete when its children read it;
	// a parent outside the walk (the merge base) only counts when it is itself selected
	selectedAncestors := make(map[string]uint64)
	for _, line := range strings.Split(strings.TrimSpace(string(revListOutput)), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		var mask uint64
		for _, parent := range fields[1:] {
			mask |= selectedAncestors[parent] | selectedBit[parent]
		}
		selectedAncestors[fields[0]] = mask
	}

	remainingBits := uint64(0)
	for _, bit := range selectedBit {
		remainingBits |= bit
	}
	remaining := slices.Clone(cherryPickedCommitHashes)
	topoOrderedCherryPickedCommitHashes := make([]string, 0, len(remaining))
	for len(remaining) > 0 {
		// pick the first commit (in user order) that has no other remaining commit as its ancestor
		pickIndex := 0
		for candidateIndex, candidate := range remaining {
			if selectedAncestors[candidate]&remainingBits&^selectedBit[candidate] == 0 {
				pickIndex = candidateIndex
				break
			}
		}
		picked := remaining[pickIndex]
		topoOrderedCherryPickedCommitHashes = append(topoOrderedCherryPickedCommitHashes, picked)
		remainingBits &^= selectedBit[picked]
		remaining = slices.Delete(remaining, pickIndex, pickIndex+1)
	}

	return topoOrderedCherryPickedCommitHashes
}

// ------------------------------------
//
// # Helper to write commit graph that improve performance of git log retrieval
//
// ------------------------------------
func (gCL *GitCommitLog) WriteCommitGraph() {
	gitArgs := []string{"commit-graph", "write", "--reachable", "--split"}
	writeCommitGraphCmdExec := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	writeCommitGraphCmdExec.Run()
}

// ------------------------------------
//
// # Git Revert for commit
//
// ------------------------------------
func (gCL *GitCommitLog) GitRevertCommit(commitHash string, parentOrder int) {
	if !gCL.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer gCL.gitProcessLock.ReleaseGitOpsLock()

	// parentOrder is only need when reverting a merge commit, other commit reverting only require the hash commit
	var gitArgs []string
	if parentOrder > 0 {
		parentOrderString := strconv.Itoa(parentOrder)
		gitArgs = []string{"revert", "--no-edit", "-m", parentOrderString, commitHash}
	} else {
		gitArgs = []string{"revert", "--no-edit", commitHash}
	}

	revertCommitCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	gCL.logging.RegisterNewLog(logging.REVERT_COMMIT_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)

	err := revertCommitCmdExecutor.Run()
	if err != nil {
		gCL.logging.RegisterNewLog(logging.REVERT_COMMIT_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.REVERT_COMMIT_OPS, err.Error()), true)
	}
}

// ------------------------------------
//
// # To get the parent(s) info for the commit hash
//
// ------------------------------------
func (gCL *GitCommitLog) GetCommitHashParentInfo(commitHash string) []CommitHashParentInfo {
	parentTarget := commitHash + "^@"

	gitArgs := []string{"show", "-s", "--no-show-signature", "--format=%H%x00%s", parentTarget}
	commitHashParentInfoCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	output, err := commitHashParentInfoCmdExecutor.Output()
	if err != nil {
		return nil
	}

	parsedCommitHashParentInfo := processGeneralGitOpsOutputIntoStringArray(output)

	var parentCommitInfoArray []CommitHashParentInfo
	for index := range parsedCommitHashParentInfo {
		parentCommitInfo := strings.SplitN(parsedCommitHashParentInfo[index], "\x00", 2)
		if len(parentCommitInfo) < 2 {
			continue
		}
		commitHashParentInfo := CommitHashParentInfo{
			ParentCommitHash:    parentCommitInfo[0],
			ParentCommitMessage: parentCommitInfo[1],
			ParentOrder:         index + 1,
		}

		parentCommitInfoArray = append(parentCommitInfoArray, commitHashParentInfo)
	}

	return parentCommitInfoArray
}

// ------------------------------------
//
//	Build git revert args for signing-required terminal execution path
//
// ------------------------------------
func (gCL *GitCommitLog) GitRevertCommitWithSigning(commitHash string, parentOrder int) []string {
	var gitArgs []string
	if parentOrder > 0 {
		parentOrderString := strconv.Itoa(parentOrder)
		gitArgs = []string{"revert", "--no-edit", "-m", parentOrderString, commitHash}
	} else {
		gitArgs = []string{"revert", "--no-edit", commitHash}
	}
	return gitArgs
}

// ------------------------------------
//
//	Get touched files for a commit
//
// ------------------------------------
func (gCL *GitCommitLog) GetCommitTouchedFiles(ctx context.Context, commitHash string) []CommitTouchedFile {
	// show -m --first-parent lists a merge commit's changes against its first parent
	// (diff-tree prints nothing for a merge, and with -m it lists the diff against every parent);
	// a root commit lists all its files
	// --root: list a root commit's files even with log.showRoot=false;
	// log.diffMerges=first-parent keeps -m on the first parent when the user configured another mode
	gitArgs := []string{"-c", "log.diffMerges=first-parent", "show", "--no-show-signature", "--no-color", "--format=", "--name-status", "-M", "-m", "--first-parent", "--root", "-z", commitHash}
	cmdExecutor := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, false)
	output, err := cmdExecutor.Output()
	if err != nil {
		return nil
	}

	parts := bytes.Split(output, []byte{0})
	var touchedFiles []CommitTouchedFile

	i := 0
	for i < len(parts) {
		status := string(parts[i])
		if status == "" {
			break
		}
		if strings.HasPrefix(status, "R") || strings.HasPrefix(status, "C") {
			if i+2 >= len(parts) {
				break
			}
			oldPath := string(parts[i+1])
			filePath := string(parts[i+2])
			touchedFiles = append(touchedFiles, CommitTouchedFile{
				Status:       status,
				FilePathname: filePath,
				OldPathname:  oldPath,
			})
			i += 3
		} else {
			if i+1 >= len(parts) {
				break
			}
			filePath := string(parts[i+1])
			touchedFiles = append(touchedFiles, CommitTouchedFile{
				Status:       status,
				FilePathname: filePath,
			})
			i += 2
		}
	}

	return touchedFiles
}

// ------------------------------------
//
//	Get diff of a single file in a commit
//
// ------------------------------------
func (gCL *GitCommitLog) GetCommitFileDiff(ctx context.Context, commitHash, filePath, oldFilePath string) []string {
	// -m --first-parent: a merge commit is shown against its first parent, matching GetCommitTouchedFiles;
	// for a rename both paths are given so -M can pair them instead of showing a whole new file
	gitArgs := []string{"-c", "core.quotePath=false", "-c", "log.diffMerges=first-parent", "show", commitHash, "-m", "--first-parent", "--root", "-M", "--stat", "-p", "--", literalPathspec(filePath)}
	if oldFilePath != "" {
		gitArgs = append(gitArgs, literalPathspec(oldFilePath))
	}
	cmdExecutor := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, true)
	gitOutput, err := cmdExecutor.Output()
	if err != nil {
		return nil
	}

	return processGeneralGitOpsOutputIntoStringArray(gitOutput)
}

// ------------------------------------
//
//	Checkout a single file from a commit into the working directory
//
// ------------------------------------
func (gCL *GitCommitLog) CheckoutFileFromCommit(ctx context.Context, commitHash, filePath string) error {
	if !gCL.gitProcessLock.CanProceedWithGitOps() {
		return fmt.Errorf("%s", gCL.gitProcessLock.OtherProcessRunningWarning())
	}
	defer gCL.gitProcessLock.ReleaseGitOpsLock()

	gitArgs := []string{"checkout", commitHash, "--", literalPathspec(filePath)}
	cmdExecutor := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, false)
	gCL.logging.RegisterNewLog(logging.CHECKOUT_COMMIT_FILE_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)

	output, err := cmdExecutor.CombinedOutput()
	if err != nil {
		gCL.logging.RegisterNewLog(logging.CHECKOUT_COMMIT_FILE_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s (%s)", logging.CHECKOUT_COMMIT_FILE_OPS, err.Error(), strings.TrimSpace(string(output))), true)
		return err
	}
	return nil
}

// ------------------------------------
//
//	Discard / Revert changes to a file from a commit into the working directory
//
// ------------------------------------
func (gCL *GitCommitLog) DiscardFileFromCommit(ctx context.Context, commitHash, filePath, oldPath string) error {
	if !gCL.gitProcessLock.CanProceedWithGitOps() {
		return fmt.Errorf("%s", gCL.gitProcessLock.OtherProcessRunningWarning())
	}
	defer gCL.gitProcessLock.ReleaseGitOpsLock()

	parents := gCL.GetCommitHashParentInfo(commitHash)
	if oldPath != "" && len(parents) > 0 {
		parentTarget := commitHash + "~1"
		checkoutArgs := []string{"checkout", parentTarget, "--", literalPathspec(oldPath)}
		checkoutExecutor := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, checkoutArgs, false)
		gCL.logging.RegisterNewLog(logging.DISCARD_COMMIT_FILE_OPS, strings.Join(checkoutArgs, " "), logging.INFO, "", true)
		if output, err := checkoutExecutor.CombinedOutput(); err != nil {
			gCL.logging.RegisterNewLog(logging.DISCARD_COMMIT_FILE_OPS, strings.Join(checkoutArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s (%s)", logging.DISCARD_COMMIT_FILE_OPS, err.Error(), strings.TrimSpace(string(output))), true)
			return err
		}

		rmArgs := []string{"rm", "-f", "--", literalPathspec(filePath)}
		rmExecutor := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, rmArgs, false)
		gCL.logging.RegisterNewLog(logging.DISCARD_COMMIT_FILE_OPS, strings.Join(rmArgs, " "), logging.INFO, "", true)
		if output, err := rmExecutor.CombinedOutput(); err != nil {
			gCL.logging.RegisterNewLog(logging.DISCARD_COMMIT_FILE_OPS, strings.Join(rmArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s (%s)", logging.DISCARD_COMMIT_FILE_OPS, err.Error(), strings.TrimSpace(string(output))), true)
			return err
		}
		return nil
	}

	var gitArgs []string
	if len(parents) == 0 {
		gitArgs = []string{"rm", "-f", "--", literalPathspec(filePath)}
	} else {
		parentTarget := commitHash + "~1"
		checkCmd := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, []string{"cat-file", "-e", fmt.Sprintf("%s:%s", parentTarget, filePath)}, false)
		if err := checkCmd.Run(); err != nil {
			gitArgs = []string{"rm", "-f", "--", literalPathspec(filePath)}
		} else {
			gitArgs = []string{"checkout", parentTarget, "--", literalPathspec(filePath)}
		}
	}

	cmdExecutor := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, false)
	gCL.logging.RegisterNewLog(logging.DISCARD_COMMIT_FILE_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)

	output, err := cmdExecutor.CombinedOutput()
	if err != nil {
		gCL.logging.RegisterNewLog(logging.DISCARD_COMMIT_FILE_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s (%s)", logging.DISCARD_COMMIT_FILE_OPS, err.Error(), strings.TrimSpace(string(output))), true)
		return err
	}
	return nil
}
