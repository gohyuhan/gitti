package keymap

import "slices"

// Action is something gitti can do. Its text is the name in keybinding.json.
type Action string

// Mode is where a key applies: a panel, a kind of popup or a state. Its text is the name in
// keybinding.json.
type Mode string

const (
	EverywhereMode    Mode = "everywhere" // every panel
	BranchesMode      Mode = "branches"
	TagsMode          Mode = "tags"
	RemotesMode       Mode = "remotes"
	WorktreesMode     Mode = "worktrees"
	FilesMode         Mode = "files"
	CommitsMode       Mode = "commits"
	ReflogMode        Mode = "reflog"
	CommitFilesMode   Mode = "commit-files"
	StashesMode       Mode = "stashes"
	LogMode           Mode = "log"
	DetailsMode       Mode = "details"
	LineEditingMode   Mode = "line-editing"
	NavigationMode    Mode = "navigation"     // lists and texts
	TextMode          Mode = "text"           // a focused text
	SearchResultsMode Mode = "search-results" // a text with a search
	MarkingMode       Mode = "marking"        // lines being marked
	InputMode         Mode = "input"          // an input of a popup
	QueryMode         Mode = "query"          // a search or a filter being typed
	PopupMode         Mode = "popup"          // every popup
	FormMode          Mode = "form"           // a popup with a text of several lines
	MergeMode         Mode = "merge"
	CherryPickMode    Mode = "cherry-pick"
	RebaseMode        Mode = "rebase"
)

const (
	FocusBranches      Action = "focus-branches"
	FocusFiles         Action = "focus-files"
	FocusCommits       Action = "focus-commits"
	FocusStashes       Action = "focus-stashes"
	FocusLog           Action = "focus-log"
	NextPanel          Action = "next-panel"
	PreviousPanel      Action = "previous-panel"
	PreviousList       Action = "previous-list"
	NextList           Action = "next-list"
	Zoom               Action = "zoom"
	NarrowLeftPanels   Action = "narrow-left-panels"
	WidenLeftPanels    Action = "widen-left-panels"
	Filter             Action = "filter"
	EditLines          Action = "edit-lines"
	Copy               Action = "copy"
	Commit             Action = "commit"
	AmendCommit        Action = "amend-commit"
	Blame              Action = "blame"
	Push               Action = "push"
	Pull               Action = "pull"
	Fetch              Action = "fetch"
	StageAll           Action = "stage-all"
	UnstageAll         Action = "unstage-all"
	ContinueOperation  Action = "continue-operation"
	AbortOperation     Action = "abort-operation"
	SkipOperation      Action = "skip-operation"
	Help               Action = "help"
	OpenRepository     Action = "open-repository"
	OpenAuthorGithub   Action = "open-author-github"
	OpenAuthorLinkedin Action = "open-author-linkedin"
	Quit               Action = "quit"

	SwitchBranch  Action = "switch-branch"
	NewBranch     Action = "new-branch"
	RenameBranch  Action = "rename-branch"
	DeleteBranch  Action = "delete-branch"
	MergeBranches Action = "merge-branches"
	RebaseBranch  Action = "rebase-branch"

	OpenTagActions   Action = "open-tag-actions"
	NewBranchFromTag Action = "new-branch-from-tag"
	DeleteTag        Action = "delete-tag"
	FetchTags        Action = "fetch-tags"
	PushTag          Action = "push-tag"

	TrackRemote  Action = "track-remote"
	AddRemote    Action = "add-remote"
	EditRemote   Action = "edit-remote"
	RemoveRemote Action = "remove-remote"

	SwitchWorktree Action = "switch-worktree"
	AddWorktree    Action = "add-worktree"
	LockWorktree   Action = "lock-worktree"
	RemoveWorktree Action = "remove-worktree"
	PruneWorktrees Action = "prune-worktrees"

	OpenFile        Action = "open-file"
	StageFile       Action = "stage-file"
	DiscardFile     Action = "discard-file"
	EditFile        Action = "edit-file"
	IgnoreFile      Action = "ignore-file"
	ResolveConflict Action = "resolve-conflict"
	StashFile       Action = "stash-file"
	StashAll        Action = "stash-all"

	OpenCommitFiles   Action = "open-commit-files"
	OpenCommit        Action = "open-commit"
	InteractiveRebase Action = "interactive-rebase"
	ResetToCommit     Action = "reset-to-commit"
	ResetLatestCommit Action = "reset-latest-commit"
	CreateTag         Action = "create-tag"
	RevertCommit      Action = "revert-commit"
	CherryPick        Action = "cherry-pick"

	OpenReflogEntry       Action = "open-reflog-entry"
	NewBranchFromReflog   Action = "new-branch-from-reflog"
	ResetToReflogEntry    Action = "reset-to-reflog-entry"
	CherryPickReflogEntry Action = "cherry-pick-reflog-entry"

	OpenCommitFile     Action = "open-commit-file"
	CheckoutCommitFile Action = "checkout-commit-file"
	DiscardCommitFile  Action = "discard-commit-file"
	LeaveCommitFiles   Action = "leave-commit-files"

	OpenStash  Action = "open-stash"
	ApplyStash Action = "apply-stash"
	PopStash   Action = "pop-stash"
	DropStash  Action = "drop-stash"

	OpenLog   Action = "open-log"
	ExportLog Action = "export-log"
	LeaveLog  Action = "leave-log"

	LeaveDetails      Action = "leave-details"
	ShowFirstDetails  Action = "show-first-details"
	ShowSecondDetails Action = "show-second-details"

	StageLine        Action = "stage-line"
	DiscardLine      Action = "discard-line"
	LeaveLineEditing Action = "leave-line-editing"

	MoveUp      Action = "move-up"
	MoveDown    Action = "move-down"
	PageUp      Action = "page-up"
	PageDown    Action = "page-down"
	GoToStart   Action = "go-to-start"
	GoToEnd     Action = "go-to-end"
	ScrollLeft  Action = "scroll-left"
	ScrollRight Action = "scroll-right"

	StartSearch  Action = "start-search"
	StartMarking Action = "start-marking"

	NextMatch     Action = "next-match"
	PreviousMatch Action = "previous-match"
	EndSearch     Action = "end-search"

	CopyMarked Action = "copy-marked"
	EndMarking Action = "end-marking"

	NextInput     Action = "next-input"
	PreviousInput Action = "previous-input"
	Paste         Action = "paste"
	CopyInput     Action = "copy-input"

	KeepQuery   Action = "keep-query"
	CancelQuery Action = "cancel-query"

	Confirm Action = "confirm"
	Close   Action = "close"

	Submit Action = "submit"

	PickBranch         Action = "pick-branch"
	NextBranchList     Action = "next-branch-list"
	PreviousBranchList Action = "previous-branch-list"

	PickCherryCommit  Action = "pick-cherry-commit"
	EditCherryPicks   Action = "edit-cherry-picks"
	ApplyCherryPicks  Action = "apply-cherry-picks"
	ChooseCherryPicks Action = "choose-cherry-picks"
	RemoveCherryPick  Action = "remove-cherry-pick"
	ClearCherryPicks  Action = "clear-cherry-picks"

	PickCommit        Action = "pick-commit"
	ShowCommitDetails Action = "show-commit-details"
	ShowCommitList    Action = "show-commit-list"
)

// binding is an action and the keys that run it.
type binding struct {
	action Action
	keys   []string
}

// modeDefaults are the actions of a mode with their default keys.
type modeDefaults struct {
	mode     Mode
	bindings []binding
}

// defaults lists every mode, with its actions in the order the help shows them.
var defaults = []modeDefaults{
	{EverywhereMode, []binding{
		{FocusBranches, []string{"1"}},
		{FocusFiles, []string{"2"}},
		{FocusCommits, []string{"3"}},
		{FocusStashes, []string{"4"}},
		{FocusLog, []string{"/"}},
		{NextPanel, []string{"tab"}},
		{PreviousPanel, []string{"shift+tab"}},
		{PreviousList, []string{"<"}},
		{NextList, []string{">"}},
		{Zoom, []string{"z"}},
		{NarrowLeftPanels, []string{"-"}},
		{WidenLeftPanels, []string{"+"}},
		{Filter, []string{"F"}},
		{EditLines, []string{"L"}},
		{Copy, []string{"y"}},
		{Commit, []string{"c"}},
		{AmendCommit, []string{"A"}},
		{Blame, []string{"b"}},
		{Push, []string{"p"}},
		{Pull, []string{"P"}},
		{Fetch, []string{"ctrl+f"}},
		{StageAll, []string{"ctrl+s"}},
		{UnstageAll, []string{"ctrl+u"}},
		{ContinueOperation, []string{"C"}},
		{AbortOperation, []string{"ctrl+a"}},
		{SkipOperation, []string{"ctrl+k"}},
		{Help, []string{"?"}},
		{OpenRepository, []string{"O"}},
		{OpenAuthorGithub, []string{"ctrl+g"}},
		{OpenAuthorLinkedin, []string{"ctrl+l"}},
		{Quit, []string{"q", "Q"}},
	}},
	{BranchesMode, []binding{
		{SwitchBranch, []string{"enter"}},
		{NewBranch, []string{"n"}},
		{RenameBranch, []string{"e"}},
		{DeleteBranch, []string{"d"}},
		{MergeBranches, []string{"m"}},
		{RebaseBranch, []string{"r"}},
	}},
	{TagsMode, []binding{
		{OpenTagActions, []string{"enter"}},
		{NewBranchFromTag, []string{"n"}},
		{DeleteTag, []string{"d"}},
		{FetchTags, []string{"f"}},
		{PushTag, []string{"ctrl+p"}},
	}},
	{RemotesMode, []binding{
		{TrackRemote, []string{"enter"}},
		{AddRemote, []string{"n"}},
		{EditRemote, []string{"e"}},
		{RemoveRemote, []string{"d"}},
	}},
	{WorktreesMode, []binding{
		{SwitchWorktree, []string{"enter"}},
		{AddWorktree, []string{"n"}},
		{LockWorktree, []string{"o"}},
		{RemoveWorktree, []string{"backspace"}},
		{PruneWorktrees, []string{"ctrl+p"}},
	}},
	{FilesMode, []binding{
		{OpenFile, []string{"enter"}},
		{StageFile, []string{"space"}},
		{DiscardFile, []string{"d"}},
		{EditFile, []string{"e"}},
		{IgnoreFile, []string{"i"}},
		{ResolveConflict, []string{"r"}},
		{StashFile, []string{"s"}},
		{StashAll, []string{"S"}},
	}},
	{CommitsMode, []binding{
		{OpenCommitFiles, []string{"enter"}},
		{OpenCommit, []string{"space"}},
		{InteractiveRebase, []string{"i"}},
		{ResetToCommit, []string{"r"}},
		{ResetLatestCommit, []string{"R"}},
		{CreateTag, []string{"t"}},
		{RevertCommit, []string{"ctrl+r"}},
		{CherryPick, []string{"ctrl+p"}},
	}},
	{ReflogMode, []binding{
		{OpenReflogEntry, []string{"enter"}},
		{InteractiveRebase, []string{"i"}},
		{NewBranchFromReflog, []string{"n"}},
		{ResetToReflogEntry, []string{"r"}},
		{CherryPickReflogEntry, []string{"ctrl+p"}},
	}},
	{CommitFilesMode, []binding{
		{OpenCommitFile, []string{"enter"}},
		{CheckoutCommitFile, []string{"c"}},
		{DiscardCommitFile, []string{"d"}},
		{LeaveCommitFiles, []string{"esc"}},
	}},
	{StashesMode, []binding{
		{OpenStash, []string{"enter"}},
		{ApplyStash, []string{"space"}},
		{PopStash, []string{"backspace"}},
		{DropStash, []string{"d"}},
	}},
	{LogMode, []binding{
		{OpenLog, []string{"enter"}},
		{ExportLog, []string{"e"}},
		{LeaveLog, []string{"esc"}},
	}},
	{DetailsMode, []binding{
		{LeaveDetails, []string{"esc"}},
		{ShowFirstDetails, []string{"["}},
		{ShowSecondDetails, []string{"]"}},
	}},
	{LineEditingMode, []binding{
		{StageLine, []string{"space"}},
		{DiscardLine, []string{"d"}},
		{LeaveLineEditing, []string{"esc"}},
	}},
	{NavigationMode, []binding{
		{MoveUp, []string{"up", "k"}},
		{MoveDown, []string{"down", "j"}},
		{PageUp, []string{"pgup"}},
		{PageDown, []string{"pgdown"}},
		{GoToStart, []string{"home", "g"}},
		{GoToEnd, []string{"end", "G"}},
		{ScrollLeft, []string{"left", "h"}},
		{ScrollRight, []string{"right", "l"}},
	}},
	{TextMode, []binding{
		{StartSearch, []string{"/"}},
		{StartMarking, []string{"v"}},
	}},
	{SearchResultsMode, []binding{
		{NextMatch, []string{"n"}},
		{PreviousMatch, []string{"N"}},
		{EndSearch, []string{"esc"}},
	}},
	{MarkingMode, []binding{
		{CopyMarked, []string{"y"}},
		{EndMarking, []string{"esc", "v"}},
	}},
	{InputMode, []binding{
		{NextInput, []string{"tab"}},
		{PreviousInput, []string{"shift+tab"}},
		{Paste, []string{"ctrl+p"}},
		{CopyInput, []string{"ctrl+y"}},
	}},
	{QueryMode, []binding{
		{KeepQuery, []string{"enter"}},
		{CancelQuery, []string{"esc"}},
	}},
	{PopupMode, []binding{
		{Confirm, []string{"enter"}},
		{Close, []string{"esc"}},
	}},
	{FormMode, []binding{
		{Submit, []string{"ctrl+e"}},
	}},
	{MergeMode, []binding{
		{PickBranch, []string{"space"}},
		{NextBranchList, []string{"tab"}},
		{PreviousBranchList, []string{"shift+tab"}},
	}},
	{CherryPickMode, []binding{
		{PickCherryCommit, []string{"space"}},
		{EditCherryPicks, []string{"e"}},
		{ApplyCherryPicks, []string{"a"}},
		{ChooseCherryPicks, []string{"ctrl+p"}},
		{RemoveCherryPick, []string{"d"}},
		{ClearCherryPicks, []string{"backspace"}},
	}},
	{RebaseMode, []binding{
		{PickCommit, []string{"space"}},
		{ShowCommitDetails, []string{">"}},
		{ShowCommitList, []string{"<"}},
	}},
}

// listModes are the modes of the lists whose rows have details.
var listModes = []Mode{
	BranchesMode, TagsMode, RemotesMode, WorktreesMode, FilesMode, CommitsMode, ReflogMode, CommitFilesMode, StashesMode,
}

// panelModes are the modes of one panel. They also accept the actions of EverywhereMode.
var panelModes = append(slices.Clone(listModes), LogMode, DetailsMode, LineEditingMode)

// PopUpModes are the modes of the popups that have more actions than confirm and close.
var PopUpModes = []Mode{FormMode, MergeMode, CherryPickMode, RebaseMode}

// typingModes are only active while the user types, so a printable key never reaches them.
var typingModes = []Mode{InputMode, QueryMode, FormMode}
