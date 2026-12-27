package api

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
)

// ------------------------------------
//
//	Check if git is installed in the system
//
// ------------------------------------
func IsGitInstalled(repoPath string) {
	gitArgs := []string{"--version"}

	cmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	cmdExecutor.Dir = repoPath
	err := cmdExecutor.Run()
	if err != nil {
		_, notInSystem := err.(*exec.Error) // check if git is not installed wihitn the system, exec Error means it the executable was no within the system
		if notInSystem {
			lipgloss.Println(i18n.LANGUAGEMAPPING.GitNotInstalledError)
			os.Exit(1)
		}
	}
}

// ------------------------------------
//
//	Check if the given path is a Git repository
//
// ------------------------------------
func IsRepoGitInitialized(repoPath string) GitRepoPath {
	gitPathInfo, err := GetGitPathInfo(repoPath)
	if err != nil {
		// .git does not exist or some other error
		PromptUserForGitInitConfirmation(repoPath)

		// reassign again if user choose to init the repo after prompt
		gitPathInfo, err = GetGitPathInfo(repoPath)
	}

	return gitPathInfo
}

// ------------------------------------
//
//	Prompt the user if they want to git init the current directory if .git is not detected
//
// ------------------------------------
func PromptUserForGitInitConfirmation(repoPath string) {
	reader := bufio.NewReader(os.Stdin)

	lipgloss.Println(i18n.LANGUAGEMAPPING.GitNotInitPrompt)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToUpper(input))

	switch input {
	case "Y":
		git.GitInit(repoPath, settings.GITTICONFIGSETTINGS.GitInitDefaultBranch)
	case "N":
		lipgloss.Println(i18n.LANGUAGEMAPPING.GitInitRefuse)
		os.Exit(0)
	default:
		lipgloss.Println(i18n.LANGUAGEMAPPING.GitInitPromptInvalidInput)
		os.Exit(1)
	}
}

// ------------------------------------
//
//	Initialize all git operation handlers with the given path and shared dependencies
//
// ------------------------------------
func InitGitOperations(absoluteGitRepoPath string, absoluteWorktreePath string, updateChannel chan string, gittiLogging *logging.GittiLogging) *GitOperations {
	gitProcessLock := git.InitGitProcessLock(gittiLogging)
	return &GitOperations{
		GitProcessLock:         gitProcessLock,
		GitBranch:              git.InitGitBranch(gitProcessLock, settings.GITTICONFIGSETTINGS.FfMerge, gittiLogging),
		GitCommit:              git.InitGitCommit(updateChannel, gitProcessLock, gittiLogging),
		GitFiles:               git.InitGitFileAt(absoluteWorktreePath, updateChannel, gitProcessLock, gittiLogging),
		GitPull:                git.InitGitPull(updateChannel, gitProcessLock, gittiLogging),
		GitRebase:              git.InitGitRebase(updateChannel, gitProcessLock, gittiLogging),
		GitStash:               git.InitGitStash(gitProcessLock, gittiLogging),
		GitRemote:              git.InitGitRemote(updateChannel, gitProcessLock, gittiLogging),
		GitCommitLog:           git.InitGitCommitLog(updateChannel, gitProcessLock, settings.GITTICONFIGSETTINGS.MaxCommitLogCount, gittiLogging),
		GitRefLog:              git.InitGitRefLog(updateChannel, gitProcessLock, settings.GITTICONFIGSETTINGS.MaxRefLogCount, gittiLogging),
		GitTag:                 git.InitGitTag(updateChannel, gitProcessLock, gittiLogging),
		GitStateUniversalUtils: git.InitGitStateUniversalUtils(absoluteGitRepoPath, gitProcessLock, gittiLogging),
		GitBlame:               git.InitGitBlame(updateChannel, gitProcessLock, gittiLogging),
		GitInteractiveRebase:   git.InitGitInteractiveRebase(updateChannel, gitProcessLock, settings.GITTICONFIGSETTINGS.MaxCommitLogCount, gittiLogging),
		GitWorktree:            git.InitGitWorktree(updateChannel, gitProcessLock, gittiLogging, absoluteWorktreePath),
	}
}

// ------------------------------------
//
//	Check and validate if the input branch name is valid and generate the valid branch name
//
// ------------------------------------
func IsBranchNameValid(branchName string) (string, bool) {
	// Git-invalid characters anywhere (except space which we replace with "-")
	// These characters must be removed entirely.
	invalidChars := regexp.MustCompile(`[~^:?*\[\\]`) // characters removed fully
	controlChars := regexp.MustCompile(`[\x00-\x1F\x7F]`)

	modified := strings.TrimSpace(branchName)
	afterModified := ""

	for modified != afterModified {
		afterModified = modified
		modified = strings.ReplaceAll(modified, " ", "-") // space → dash
		modified = invalidChars.ReplaceAllString(modified, "")
		modified = controlChars.ReplaceAllString(modified, "")

		// Remove special disallowed sequences
		modified = strings.ReplaceAll(modified, "..", "")
		modified = strings.ReplaceAll(modified, "/./", "/")
		modified = strings.ReplaceAll(modified, "@{", "")
		modified = strings.ReplaceAll(modified, "//", "/")
	}

	// loop check till the prefix and suffix is clean and valid
	prefixClean := false
	suffixClean := false
	for !prefixClean || !suffixClean {
		// mark the prefix and suffix as clean first
		prefixClean = true
		suffixClean = true

		// prefix
		if strings.HasPrefix(modified, "/") {
			modified = strings.TrimLeft(modified, "/")
			prefixClean = false
		}
		if strings.HasPrefix(modified, ".") {
			modified = strings.TrimLeft(modified, ".")
			prefixClean = false
		}
		if strings.HasPrefix(modified, "refs/") {
			modified = strings.TrimPrefix(modified, "refs/")
			prefixClean = false
		}
		if strings.HasPrefix(modified, "-") {
			modified = strings.TrimLeft(modified, "-")
			prefixClean = false
		}

		// suffix
		if strings.HasSuffix(modified, "/") {
			modified = strings.TrimRight(modified, "/")
			suffixClean = false
		}
		if strings.HasSuffix(modified, ".") {
			modified = strings.TrimRight(modified, ".")
			suffixClean = false
		}
		if strings.HasSuffix(modified, ".lock") {
			modified = strings.TrimSuffix(modified, ".lock")
			suffixClean = false
		}
	}

	if modified == "@" {
		modified = ""
	}

	// Determine if original was already valid
	isValid := (modified == branchName)

	return modified, isValid
}

// ------------------------------------
//
//	Get the top-level, absolute git path and the absolute worktree path
//
// ------------------------------------
func GetGitPathInfo(repoPath string) (GitRepoPath, error) {
	// get the most absolute git folder path
	absGitPathArgs := []string{"rev-parse", "--absolute-git-dir"}
	absGitPathCmd := executor.RunGitCmdAt(repoPath, absGitPathArgs, false)
	absGitPathOutput, absGitPathErr := absGitPathCmd.Output()

	if absGitPathErr != nil {
		return GitRepoPath{}, fmt.Errorf("not git initialized")
	}

	// get the top level git path
	topLevelGitPathArgs := []string{"rev-parse", "--show-toplevel"}
	topLevelGitPathCmd := executor.RunGitCmdAt(repoPath, topLevelGitPathArgs, false)
	topLevelGitPathOutput, topLevelGitPathErr := topLevelGitPathCmd.Output()
	if topLevelGitPathErr != nil {
		return GitRepoPath{}, fmt.Errorf("not git initialized")
	}

	repoName := filepath.Base(strings.TrimSpace(string(topLevelGitPathOutput)))

	absoluteGitRepoPath := strings.TrimSpace(string(absGitPathOutput))

	// get the common (main) git dir; differs from the absolute git dir when running
	// inside a linked worktree. Used as the file-watch root so worktree add/remove
	// (which lands in the shared .git/worktrees) is observed.
	// --path-format=absolute forces git to return a full path (plain --git-common-dir
	// may be relative to cwd, which is not reliably the repo dir)
	repoMainGitDirPath := absoluteGitRepoPath
	mainGitDirArgs := []string{"rev-parse", "--path-format=absolute", "--git-common-dir"}
	mainGitDirCmd := executor.RunGitCmdAt(repoPath, mainGitDirArgs, false)
	mainGitDirOutput, mainGitDirErr := mainGitDirCmd.Output()
	if mainGitDirErr == nil {
		if commonDir := strings.TrimSpace(string(mainGitDirOutput)); commonDir != "" {
			repoMainGitDirPath = commonDir
		}
	}

	gitRepoPath := GitRepoPath{
		AbsoluteGitRepoPath:  absoluteGitRepoPath,
		RepoMainGitDirPath:   repoMainGitDirPath,
		TopLevelRepoPath:     strings.TrimSpace(string(topLevelGitPathOutput)),
		AbsoluteWorktreePath: strings.TrimSpace(string(topLevelGitPathOutput)),
		RepoName:             repoName,
	}

	return gitRepoPath, nil
}

// ------------------------------------
//
//	Check if git operations require signing
//
// ------------------------------------
func CheckSigningRequiredOperation(repoPath string) (bool, bool, bool) {
	var commitRequireSigning bool
	var tagRequireSigning bool
	var pushRequireSigning bool

	commitSigningGitArgs := []string{"config", "--type=bool", "commit.gpgsign"}
	tagSigningGitArgs := []string{"config", "--type=bool", "tag.gpgsign"}
	pushSigningGitArgs := []string{"config", "--get", "push.gpgsign"}

	commitSigningCmdExecutor := executor.RunGitCmdAt(repoPath, commitSigningGitArgs, false)
	tagSigningCmdExecutor := executor.RunGitCmdAt(repoPath, tagSigningGitArgs, false)
	pushSigningCmdExecutor := executor.RunGitCmdAt(repoPath, pushSigningGitArgs, false)

	commitRequireSigningOutput, commitRequireSigningErr := commitSigningCmdExecutor.Output()
	tagRequireSigningOutput, tagRequireSigningErr := tagSigningCmdExecutor.Output()
	pushRequireSigningOutput, pushRequireSigningErr := pushSigningCmdExecutor.Output()

	if commitRequireSigningErr != nil {
		commitRequireSigning = false
	} else {
		commitRequireSigning = strings.ToLower(strings.TrimSpace(string(commitRequireSigningOutput))) == "true"
	}

	if tagRequireSigningErr != nil {
		tagRequireSigning = false
	} else {
		tagRequireSigning = strings.ToLower(strings.TrimSpace(string(tagRequireSigningOutput))) == "true"
	}

	if pushRequireSigningErr != nil {
		pushRequireSigning = false
	} else {
		output := strings.ToLower(strings.TrimSpace(string(pushRequireSigningOutput)))
		pushRequireSigning = output == "true" || output == "if-asked"
	}

	return commitRequireSigning, tagRequireSigning, pushRequireSigning
}

func IsBareRepo() bool {
	var isBareRepo bool
	isBareRepoGitArgs := []string{"rev-parse", "--is-bare-repository"}

	isBareRepoCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(isBareRepoGitArgs, false)

	isBareRepoOutput, isBareRepoErr := isBareRepoCmdExecutor.Output()

	if isBareRepoErr != nil {
		isBareRepo = false
	} else {
		isBareRepo = strings.ToLower(strings.TrimSpace(string(isBareRepoOutput))) == "true"
	}

	return isBareRepo
}
