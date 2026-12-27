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

type GitAddRemoteResultEventDataStructure struct {
	Result  []string
	Success bool
}

type GitCommitResultEventDataStructure struct {
	Success bool
}

type GitAmendCommitResultEventDataStructure struct {
	Success bool
}

type InteractiveRebaseFetchCommitInfoListEventDataStructure struct {
	CommitInfos []git.CommitInfo
	ListItems   []list.Item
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
