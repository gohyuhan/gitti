package types

import (
	"charm.land/bubbles/v2/list"
	"github.com/gohyuhan/gitti/api"
	"github.com/gohyuhan/gitti/api/git"
)

// ---------------------------------
//
// tea msg (interface, include custom data structure)
//
// ---------------------------------
type GittiTuiUpdateMsg struct {
	Event string
	Data  interface{}
}

type DetailPanelStateAndLayoutUpdateEventDataStructure struct {
	Contents   [2]DetailContent
	IsSplit    bool           // whether the second panel is shown
	DiffSource git.DiffSource // zero when the content is not the diff of a changed file
}

// CommitsOnlyOnBranchEventDataStructure is the count for the delete confirmation PopUp
type CommitsOnlyOnBranchEventDataStructure struct {
	PopUp PopUp
	Count int
	Err   error
}

// PopUpRun is one run of the operation of a popup that can start it several times. The popup counts
// its runs, and a cancelled run is over.
type PopUpRun struct {
	PopUp PopUp
	Run   int
}

type GitAddRemoteResultEventDataStructure struct {
	PopUpRun
	Result  []string
	Success bool
}

type GitCommitResultEventDataStructure struct {
	PopUpRun
	Success bool
}

type GitAmendCommitResultEventDataStructure struct {
	PopUpRun
	Success bool
}

type InteractiveRebaseFetchCommitInfoListEventDataStructure struct {
	PopUp       PopUp // the one that asked for the commits
	CommitInfos []git.CommitInfo
	ListItems   []list.Item
}

// LatestCommitReadEventDataStructure is the message of the latest commit, for the amend popup
type LatestCommitReadEventDataStructure struct {
	GitCommit *git.GitCommit // of the worktree that was asked
	git.LatestCommitMsgAndDesc
}

type CommitFilesReadEventDataStructure struct {
	CommitHash string
	Files      []list.Item
}

// WorktreeReadEventDataStructure is what git says about the worktree to switch to
type WorktreeReadEventDataStructure struct {
	Sequence             uint64 // WorktreeSwitchSequence of the request
	Paths                api.GitRepoPath
	CommitRequireSigning bool
	TagRequireSigning    bool
	PushRequireSigning   bool
	Err                  error
}
