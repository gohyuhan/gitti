package types

import (
	"charm.land/bubbles/v2/list"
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
	ContentLine              string
	ContentLine2             string
	OgLineDiff1              []string
	OgLineDiff2              []string
	SetForDetailComponentTwo bool
	DiffSource               git.DiffSource // zero when the content is not the diff of a changed file
}

type CommitsOnlyOnBranchEventDataStructure struct {
	BranchName string
	Count      int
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
	PopUpModel  string
	CommitInfos []git.CommitInfo
	ListItems   []list.Item
}

type CommitFilesReadEventDataStructure struct {
	CommitHash string
	Files      []list.Item
}
