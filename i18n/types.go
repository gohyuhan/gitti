package i18n

// this was use to structure for the global keybinding
const (
	TITLE = "TITLE"
	INFO  = "INFO"
	WARN  = "WARN"
)

type KeyBindingMappingFormat struct {
	KeyBindingLine  string
	TitleOrInfoLine string
	LineType        string
}

type FeatureInstructionMappingFormat struct {
	Feature          string
	InstructionLines []string
	LineType         string
}

// -------------------------------------------------------
//
//	Language Data Structure
//	* the sequence and structure will follow EN's
//
// -------------------------------------------------------
type LanguageMapping struct {
	AboutGitti []string
	// Updater related
	UpdaterDownloadPrompt               string
	UpdaterAlreadyLatest                string
	UpdaterFailToCheckForUpdate         string
	UpdaterUnSupportedOS                string
	UpdaterDownloadFail                 string
	UpdaterBinaryReplaceFail            string
	UpdaterDownloading                  string
	UpdaterDownloadUnexpectedStatusCode string
	UpdaterDownloadSuccess              string
	UpdaterRequiresSudo                 string
	UpdaterAutoUpdaterEnable            string
	UpdaterAutoUpdaterDisable           string
	UpdaterAutoUpdaterSetError          string
	// flag expalnation
	CommandDescription           string
	FlagsOneAtATime              string
	FlagGlobalAlone              string
	FlagNeedsValue               string
	FlagVersion                  string
	FlagLangCode                 string
	FlagInitDefaultBranch        string
	FlagAutoUpdate               string
	FlagUpdate                   string
	FlagGlobal                   string
	FlagEditor                   string
	FlagMaxCommitLogCount        string
	FlagMaxRefLogCount           string
	FlagAllowCommitGraphWrite    string
	FlagMaxLogCount              string
	FlagShowXLog                 string
	FlagOverrideSigningUISuspend string
	FlagFfMerge                  string
	// Run Error
	FailToGetCWD                string
	TuiRunFail                  string
	OtherGitOpsIsRunningWarning string
	GittiDoesNotSupportBareRepo string
	// i18n
	LanguageNotSupportedPanic string
	SettingNotSaved           string
	LanguageSet               string
	// init default branch
	GittiDefaultBranchSet              string
	GittiDefaultAndGitDefaultBranchSet string
	// set editor related
	EditorTitle       string
	EditorDescription string
	EditorInstruction string
	EditorSetError    string
	EditorSetSuccess  string
	// Gitti terminal text
	GitNotInstalledError             string
	GitNotInitPrompt                 string
	GitInitRefuse                    string
	GitInitPromptInvalidInput        string
	GitCertainStateStillInProgress   string
	MaxCommitLogCountSet             string
	MaxCommitLogCountSetError        string
	MaxRefLogCountSet                string
	MaxRefLogCountSetError           string
	AllowCommitGraphWriteEnabled     string
	AllowCommitGraphWriteDisabled    string
	AllowCommitGraphWriteSetError    string
	MaxLogCountSet                   string
	MaxLogCountSetError              string
	ShowXLogSet                      string
	ShowXLogTooSmall                 string
	ShowXLogSetError                 string
	OverrideSigningUISuspendEnabled  string
	OverrideSigningUISuspendDisabled string
	OverrideSigningUISuspendSetError string
	FfMergeEnabled                   string
	FfMergeDisabled                  string
	FfMergeSetError                  string
	// Gitti UI text
	Branches                    string
	ModifiedFiles               string
	CommitLog                   string
	CommitFilesTitleFormat      string
	RefLog                      string
	Stash                       string
	Tag                         string
	Remote                      string
	Worktree                    string
	WorktreeIsMain              string
	WorktreeIsCurrent           string
	WorktreeIsLocked            string
	WorktreeIsPrunable          string
	WorktreeLockedReason        string
	Fetch                       string
	Push                        string
	FileTypeUnSupportedPreview  string
	TerminalSizeWarning         string
	CurrentTerminalHeight       string
	MinimumTerminalHeight       string
	CurrentTerminalWidth        string
	MinimumTerminalWidth        string
	Loading                     string
	TimeAgoParseError           string
	TimeAgoJustNow              string
	TimeAgoSeconds              string
	TimeAgoMinutes              string
	TimeAgoHours                string
	TimeAgoDays                 string
	TimeAgoMonths               string
	TimeAgoYears                string
	StagedTitle                 string
	UnstagedTitle               string
	LineEditingModeTitle        string
	CherryPickTitle             string
	EditCherryPickTitle         string
	ApplyCherryPickTitle        string
	CherryPickOpsSelectionTitle string
	CherryPickApplyConfirmTitle string
	// for Key Bindings
	KeyBindingPausedOperationContinueAndAbort                  []string
	KeyBindingPausedOperationSkip                              string
	KeyBindingForGitStatusComponent                            []string
	KeyBindingLocalBranchComponentIsCheckOut                   []string
	KeyBindingLocalBranchComponentIsDetached                   []string
	KeyBindingLocalBranchComponentDefault                      []string
	KeyBindingLocalBranchComponentNone                         []string
	KeyBindingTagComponentNone                                 []string
	KeyBindingTagComponentDefault                              []string
	KeyBindingRemoteComponentNone                              []string
	KeyBindingRemoteComponentDefault                           []string
	KeyBindingWorktreeComponentMainWorktree                    []string
	KeyBindingWorktreeComponentMainWorktreeSwitchable          []string
	KeyBindingWorktreeComponent                                []string
	KeyBindingWorktreeComponentCurrentWorktree                 []string
	KeyBindingWorktreeComponentSwitchable                      []string
	KeyBindingModifiedFilesComponentConflict                   []string
	KeyBindingModifiedFilesComponentIsStaged                   []string
	KeyBindingModifiedFilesComponentDefault                    []string
	KeyBindingModifiedFilesComponentUntracked                  []string
	KeyBindingModifiedFilesComponentNone                       []string
	KeyBindingCommitLogComponentNone                           []string
	KeyBindingCommitLogComponent                               []string
	KeyBindingCommitFilesComponentNone                         []string
	KeyBindingCommitFilesComponent                             []string
	KeyBindingRefLogComponentNone                              []string
	KeyBindingRefLogComponent                                  []string
	KeyBindingLogComponent                                     []string
	KeyBindingKeyDetailComponent                               []string
	KeyBindingKeyDetailComponentLineEditingEligible            []string
	KeyBindingKeyDetailComponentLineEditing                    []string
	KeyBindingKeyStashComponent                                []string
	KeyBindingKeyStashComponentNone                            []string
	KeyBindingForCommitPopUp                                   []string
	KeyBindingForAmendCommitPopUp                              []string
	KeyBindingForAddRemotePromptPopUp                          []string
	KeyBindingForGitRemotePushPopUp                            []string
	KeyBindingForChooseRemotePopUp                             []string
	KeyBindingForChoosePushTypePopUp                           []string
	KeyBindingForChooseCopyValuePopUp                          []string
	KeyBindingForChooseNewBranchTypePopUp                      []string
	KeyBindingForCreateNewBranchPopUp                          []string
	KeyBindingForWorktreeAddNewWorktreePopUp                   []string
	KeyBindingForWorktreeAddNewWorktreeOutputPopUp             []string
	KeyBindingForWorktreeLockReasonInputPopUp                  []string
	KeyBindingForWorktreeRemoveConfirmationPopUp               []string
	KeyBindingForChooseSwitchBranchTypePopUp                   []string
	KeyBindingForSwitchBranchOutputPopUp                       []string
	KeyBindingForChooseGitPullTypePopUp                        []string
	KeyBindingForGitPullOutputPopUp                            []string
	KeyBindingForGitOperationFailedPopUp                       []string
	KeyBindingForConfirmPopUp                                  []string
	KeyBindingForGitStashMessagePopUp                          []string
	KeyBindingForGitDiscardTypeOptionPopUp                     []string
	KeyBindingForGitResolveConflictOptionPopUp                 []string
	KeyBindingForGitDiscardConfirmPromptPopUp                  []string
	KeyBindingForGitCheckoutCommitFileConfirmPromptPopUp       []string
	KeyBindingForGitStashOperationOutputPopUp                  []string
	KeyBindingForGitStashConfirmPromptPopUp                    []string
	KeyBindingForGitDeleteBranchOutputPopUp                    []string
	KeyBindingForGitDeleteBranchConfirmPromptPopUp             []string
	KeyBindingForCreateBranchBasedOnRemotePopUp                []string
	KeyBindingForCreateBranchBasedOnRemoteOutputPopUp          []string
	KeyBindingForGitResetLatestCommitTypeOptionPopUp           []string
	KeyBindingForGitResetLatestCommitConfirmPromptPopUp        []string
	KeyBindingForGitResetToSelectedCommitTypeOptionPopUp       []string
	KeyBindingForGitResetToSelectedCommitConfirmPromptPopUp    []string
	KeyBindingForGitCherryPickOptionSelectionPopUp             []string
	KeyBindingForGitCherryPickPopUp                            []string
	KeyBindingForGitEditCherryPickPopUp                        []string
	KeyBindingForGitCherryPickApplyConfirmPopUp                []string
	KeyBindingForGitDiscardFileLineChangeConfirmPopUp          []string
	KeyBindingForKeybindingAndFeatureInstructionsPopUp         []string
	KeyBindingForCreateTagPopUp                                []string
	KeyBindingForCreateTagConfirmationPopUp                    []string
	KeyBindingForChooseTagActionPopUp                          []string
	KeyBindingForChooseDeleteTagOptionPopUp                    []string
	KeyBindingForChooseRemoteForDeleteRemoteTagPopUp           []string
	KeyBindingForDeleteTagOutputPopUp                          []string
	KeyBindingForChoosePushTagOptionPopUp                      []string
	KeyBindingForPushTagOutputPopUp                            []string
	KeyBindingForChooseFetchTagOptionPopUp                     []string
	KeyBindingForFetchTagOutputPopUp                           []string
	KeyBindingForRemoveRemoteConfirmationPopUp                 []string
	KeyBindingForRemoteAsTrackingUpstreamConfirmationPopUp     []string
	KeyBindingForEditRemotePromptPopUp                         []string
	KeyBindingForGitRevertParentOptionSelectionPopUp           []string
	KeyBindingForGitRevertConfirmationPopUp                    []string
	KeyBindingForGitCherryPickFromRefLogApplyConfirmationPopUp []string
	KeyBindingForGitRebaseBranchInputPopUp                     []string
	KeyBindingForGitRebaseOutputPopUp                          []string
	KeyBindingForChooseRemoteBranchOptionPopUp                 []string
	KeyBindingForChooseBranchOptionForMergePopUp               []string
	KeyBindingForBranchMergeOutputPopUp                        []string
	KeyBindingForBlamePopUpFilePathSelection                   []string
	KeyBindingForBlamePopUpBlameView                           []string
	KeyBindingForInteractiveRebaseOptionPopUp                  []string
	KeyBindingForInteractiveRebaseFixupSquashSelectionPopUp    []string
	KeyBindingForInteractiveRebaseFixupSquashCommitPopUp       []string
	KeyBindingForInteractiveRebaseFixupSquashOutputPopUp       []string
	KeyBindingForInteractiveRebaseRewordSelectionPopUp         []string
	KeyBindingForInteractiveRebaseRewordCommitPopUp            []string
	KeyBindingForInteractiveRebaseRewordOutputPopUp            []string
	KeyBindingForInteractiveRebaseDropSelectionPopUp           []string
	KeyBindingForInteractiveRebaseDropOutputPopUp              []string
	// -----------------
	//  For Pop Up
	// -----------------
	// Global Key KeyBinding
	GlobalKeyBinding []KeyBindingMappingFormat
	// Local Branch Component KeyBinding
	LocalBranchComponentKeyBinding []KeyBindingMappingFormat
	// Tag Component KeyBinding
	TagComponentKeyBinding []KeyBindingMappingFormat
	// Remote Component KeyBinding
	RemoteComponentKeyBinding []KeyBindingMappingFormat
	// Worktree Component KeyBinding
	WorktreeComponentKeyBinding []KeyBindingMappingFormat
	// Modified Files Component KeyBinding
	ModifiedFilesComponentKeyBinding []KeyBindingMappingFormat
	// Commit Log Component KeyBinding
	CommitLogComponentKeyBinding []KeyBindingMappingFormat
	// Commit Files Component KeyBinding
	CommitFilesComponentKeyBinding []KeyBindingMappingFormat
	// Ref Log Component KeyBinding
	RefLogComponentKeyBinding []KeyBindingMappingFormat
	// Stash Component KeyBinding
	StashComponentKeyBinding []KeyBindingMappingFormat
	// Log Component KeyBinding
	LogComponentKeyBinding []KeyBindingMappingFormat
	// Detail Component KeyBinding
	DetailComponentKeyBinding []KeyBindingMappingFormat
	// Feature Instructions
	FeatureInstructions []FeatureInstructionMappingFormat
	// commit
	CommitPopUpMessageTitle                                  string
	CommitPopUpMessageInputPlaceHolder                       string
	CommitPopUpDescriptionTitle                              string
	CommitPopUpCommitDescriptionInputPlaceHolder             string
	CommitPopUpProcessing                                    string
	CommitPopUpMessageTitleAmendVersion                      string
	CommitPopUpMessageInputPlaceHolderAmendVersion           string
	CommitPopUpDescriptionTitleAmendVersion                  string
	CommitPopUpCommitDescriptionInputPlaceHolderAmendVersion string
	CommitMessageMustBeProvided                              string
	// prompt to add remote origin
	AddRemotePopUpPrompt                 string
	AddRemotePopUpRemoteNameTitle        string
	AddRemotePopUpRemoteNamePlaceHolder  string
	AddRemotePopUpRemoteUrlTitle         string
	AddRemotePopUpRemoteUrlPlaceHolder   string
	AddRemotePopUpRemoteAddSuccess       string
	AddRemotePopUpInvalidRemoteUrlFormat string
	// git push
	GitRemotePushPopUpTitle      string
	GitRemotePushPopUpProcessing string
	GitRemotePushOptionTitle     string
	CopyPopupTitle               string
	CopyFullHash                 string
	CopyShortHash                string
	CopySubject                  string
	CopyAuthor                   string
	CopyBranchName               string
	CopyUpstreamName             string
	CopyRelativePath             string
	CopyAbsolutePath             string
	CopyFileName                 string
	CopyTagName                  string
	CopyStashRef                 string
	CopyRemoteName               string
	CopyRemoteURL                string
	CopyWorktreePath             string
	CopyLoading                  string
	CopyUnavailable              string
	CopyInProgress               string
	CopyLookupFailed             string
	CopyFailed                   string
	CopySucceeded                string
	IgnoreTracked                string
	IgnoreNotUntracked           string
	IgnoreAlreadyPresent         string
	IgnoreSucceeded              string
	IgnoreFailed                 string
	IgnoreVerifyFailed           string
	IgnoreRefreshFailed          string
	IgnoreStillVisible           string
	IgnoreInProgress             string
	// Choose Remote
	ChooseRemoteTitle string
	// Choose push option
	NormalPush                     string
	ForcePushSafe                  string
	ForcePushDangerous             string
	PushTargetTitle                string
	PushTargetNewUpstream          string // remote branch
	PushTargetUpstream             string // remote branch
	PushNotOnABranch               string
	PushNoCommitYet                string
	PushSafetyCheckFailed          string // error
	PushStoppedUnseenCommits       string // remote branch, number of commits
	PushStoppedUnseenCommitsAdvice string // name of the dangerous force push option
	// Create New Branch
	CreateNewBranchPrompt          string
	EnterRemoteBranchPrompt        string
	CreateNewWorktreePrompt        string
	NewWorktreeBranchPrompt        string
	WorktreeLockReasonPrompt       string
	WorktreeLockReasonTitle        string
	WorktreeRemoveConfirmation     string
	AddNewWorktreeTitle            string
	NewWorktreeTitle               string
	AddingNewWorktree              string
	NewWorktreeBranchTitle         string
	ChooseNewBranchTypeTitle       string
	NewBranchInvalidWarning        string
	RenameBranchTitle              string
	CreateNewBranchBasedOnTagTitle string
	// Create Branch Option
	CreateNewBranchTitle                                 string
	CreateNewBranchDescription                           string
	CreateNewBranchAndSwitchTitle                        string
	CreateNewBranchAndSwitchDescription                  string
	CreateNewBranchBasedOnRemoteUserInputTitle           string
	CreateNewBranchBasedOnRemoteUserInputDescription     string
	CreateNewBranchBasedOnRemoteUserSelectionTitle       string
	CreateNewBranchBasedOnRemoteUserSelectionDescription string
	RemoteOriginTitle                                    string
	EnterRemoteBranchTitle                               string
	ChooseRemoteBranchOptionTitle                        string
	CreatingNewBranchBasedOnRemoteTitle                  string
	CreatingNewBranchBasedOnRemoteProcessing             string
	// switch branch
	ChooseSwitchBranchTypeTitle string
	// Switch Branch Option
	SwitchBranchTitle                  string
	SwitchBranchDescription            string
	SwitchBranchWithChangesTitle       string
	SwitchBranchWithChangesDescription string
	// Checkout Tag Option
	CheckoutTagTitle                  string
	CheckoutTagDescription            string
	CheckoutTagWithChangesTitle       string
	CheckoutTagWithChangesDescription string
	// for switch branch output
	SwitchBranchSwitchingToPopUpTitle            string
	SwitchBranchPopUpSwitchProcessing            string
	SwitchBranchPopUpSwitchWithChangesProcessing string
	// Git Pull Option
	ChoosePullOptionPrompt string
	GitPullOption          string
	GitPullRebaseOption    string
	GitPullMergeOption     string
	// for git pull output
	GitPullTitle      string
	GitPullProcessing string
	// for stash message prompt
	GitStashMessageTitle       string
	GitStashMessagePlaceholder string
	// for git discard type option list
	GitDiscardTypeOptionTitle     string
	GitDiscardWhole               string
	GitDiscardUnstage             string
	GitDiscardAndRevertRename     string
	GitDiscardWholeInfo           string
	GitDiscardUnstageInfo         string
	GitDiscardAndRevertRenameInfo string
	// for discard confirmation prompt
	GitDiscardWholeConfirmation            string
	GitDiscardUnstageConfirmation          string
	GitDiscardUntrackedConfirmation        string
	GitDiscardNewlyAddedorCopyConfirmation string
	GitDiscardAndRevertRenameConfirmation  string
	GitDiscardCommitFileConfirmation       string
	GitCheckoutCommitFileConfirmation      string
	// for stash operation title (used in output pop up)
	GitStashAllTitle   string
	GitStashFileTitle  string
	GitStashApplyTitle string
	GitStashDropTitle  string
	GitStashPopTitle   string
	// for stash operation processing (used in output pop up)
	GitStashAllProcessing   string
	GitStashFileProcessing  string
	GitStashApplyProcessing string
	GitStashDropProcessing  string
	GitStashPopProcessing   string
	// for stash operation confirm prompt
	GitApplyStashConfirmation string
	GitDropStashConfirmation  string
	GitPopStashConfirmation   string
	// for resolve conflict option list
	GitResolveConflictOptionTitle             string
	GitResolveConflictReset                   string
	GitResolveConflictAcceptOursChanges       string
	GitResolveConflictAcceptTheirsChanges     string
	GitResolveConflictResetInfo               string
	GitResolveConflictAcceptOursChangesInfo   string
	GitResolveConflictAcceptTheirsChangesInfo string
	// for git delete branch
	GitDeleteBranchTitle         string
	GitDeleteBranchComfirmPrompt string
	GitDeleteBranchLosesCommits  string // count
	DeletingBranch               string
	// for git reset latest commit
	GitResetLatestCommitTypeOptionTitle       string
	GitResetToSelectedCommitTypeOptionTitle   string
	GitResetSoft                              string
	GitResetHard                              string
	GitResetMixed                             string
	GitResetSoftInfo                          string
	GitResetHardInfo                          string
	GitResetMixedInfo                         string
	GitResetLatestCommitSoftConfirmation      string
	GitResetLatestCommitHardConfirmation      string
	GitResetLatestCommitMixedConfirmation     string
	GitResetToSelectedCommitSoftInfo          string
	GitResetToSelectedCommitHardInfo          string
	GitResetToSelectedCommitMixedInfo         string
	GitResetToSelectedCommitSoftConfirmation  string
	GitResetToSelectedCommitHardConfirmation  string
	GitResetToSelectedCommitMixedConfirmation string
	// for cherry pick
	CherryPickOpsTitle            string
	CherryPickOpsDescription      string
	EditCherryPickOpsTitle        string
	EditCherryPickOpsDescription  string
	ApplyCherryPickOpsTitle       string
	ApplyCherryPickOpsDescription string
	CherryPickedFromBranch        string
	// for discard file line change
	GitDiscardFileLineChangeConfirmTitle string
	// for tag
	CreateTagPopUpNameTitle                  string
	CreateTagPopUpNameInputPlaceHolder       string
	CreateTagPopUpMessageTitle               string
	CreateTagPopUpMessageInputPlaceHolder    string
	CreateTagConfirmation                    string
	ChooseTagActionTitle                     string
	ChooseTagActionCheckoutOption            string
	ChooseTagActionCheckoutOptionInfo        string
	ChooseTagActionCreateBranchOption        string
	ChooseTagActionCreateBranchOptionInfo    string
	ChooseDeleteTagOptionTitle               string
	DeleteTagPopUpDeleteLocalTagOption       string
	DeleteTagPopUpDeleteLocalTagOptionInfo   string
	DeleteTagPopUpDeleteRemoteTagOption      string
	DeleteTagPopUpDeleteRemoteTagOptionInfo  string
	DeleteTagOutputPopUpTitle                string
	DeleteTagDeleting                        string
	ChoosePushTagOptionTitle                 string
	PushTagPopUpPushTagOption                string
	PushTagPopUpPushTagOptionInfo            string
	PushTagPopUpPushAllTagOption             string
	PushTagPopUpPushAllTagOptionInfo         string
	PushTagPopUpPushForceTagOption           string
	PushTagPopUpPushForceTagOptionInfo       string
	PushTagPopUpPushAllForceTagOption        string
	PushTagPopUpPushAllForceTagOptionInfo    string
	PushTagOutputPopUpTitle                  string
	PushTagPushing                           string
	ChooseFetchTagOptionTitle                string
	FetchTagPopUpFetchTagOption              string
	FetchTagPopUpFetchTagOptionInfo          string
	FetchTagPopUpFetchOverwriteTagOption     string
	FetchTagPopUpFetchOverwriteTagOptionInfo string
	FetchTagPopUpFetchPruneTagOption         string
	FetchTagPopUpFetchPruneTagOptionInfo     string
	FetchTagPopUpFetchMirrorTagOption        string
	FetchTagPopUpFetchMirrorTagOptionInfo    string
	FetchTagOutputPopUpTitle                 string
	FetchTagFetching                         string
	// for remote
	RemoveRemoteTitle                    string
	SetRemoteUpstreamTrackingTitle       string
	EditRemotePopUpRemoteNameTitle       string
	EditRemotePopUpRemoteUrlTitle        string
	EditRemotePopUpRemoteNamePlaceHolder string
	EditRemotePopUpRemoteUrlPlaceHolder  string
	// for commit revert
	GitRevertParentOptionSelectionTitle string
	GitRevertConfirmationTitle          string
	// for reflog
	GitCherryPickFromRefLogApplyConfirmationTitle string
	// for rebase
	GitRebaseUseLocalBranch                       string
	GitRebaseUseLocalBranchDesc                   string
	RebaseBranchNameInputPlaceholder              string
	GitRebaseBranchInputPopUpTitleForLocalBranch  string
	GitRebaseBranchInputPopUpTitleForRemoteBranch string
	GitRebaseTitle                                string
	GitRebaseProcessing                           string
	// for git merge
	ChooseBranchOptionForGitMergeTitle   string
	SelectedBranchOptionForGitMergeTitle string
	GitMergeOutputTitle                  string
	BranchMerging                        string
	// for blame
	BlameFilePathFilterPlaceholder string
	GitTrackedFileTitle            string
	BlameViewportTitle             string
	RemoteBranchFilterPlaceholder  string
	// for interactive rebase
	InteractiveRebaseFixupMustHaveAtLeastTwoSelectedError                    string
	InteractiveRebaseFixupBaseSelectionMustNotBeMergeCommitError             string
	InteractiveRebaseFixupBaseCommitCannotBeAMergeCommit                     string
	SetUpstreamRequiresLocalBranch                                           string
	InteractiveRebaseCommitOutOfRangeError                                   string
	InteractiveRebaseFixupPositionMismatchError                              string
	InteractiveRebaseRewordPositionMismatchError                             string
	InteractiveRebaseFixupSquashWarning                                      string
	InteractiveRebaseRewordWarning                                           string
	InteractiveRebaseFixupSquash                                             string
	InteractiveRebaseFixupSquashDescription                                  string
	InteractiveRebaseFixupSquashCommitPopUpMessageInputPlaceHolder           string
	InteractiveRebaseFixupSquashCommitPopUpCommitDescriptionInputPlaceHolder string
	InteractiveRebaseFixupSquashCommitMessageTitle                           string
	InteractiveRebaseFixupSquashCommitDescriptionTitle                       string
	InteractiveRebaseFixupSquashOutputPopUpTitle                             string
	InteractiveRebaseFixupSquashing                                          string
	InteractiveRebaseRewordOutputPopUpTitle                                  string
	InteractiveRebaseRewording                                               string
	InteractiveRebaseReword                                                  string
	InteractiveRebaseRewordDescription                                       string
	InteractiveRebaseRewordCommitPopUpMessageInputPlaceHolder                string
	InteractiveRebaseRewordCommitPopUpCommitDescriptionInputPlaceHolder      string
	InteractiveRebaseRewordCommitCannotBeAMergeCommit                        string
	InteractiveRebaseRewordCommitMessageTitle                                string
	InteractiveRebaseRewordCommitDescriptionTitle                            string
	InteractiveRebaseDrop                                                    string
	InteractiveRebaseDropDescription                                         string
	InteractiveRebaseDropWarning                                             string
	InteractiveRebaseDropConfirmation                                        string // number of commits
	AbortConfirmation                                                        string // git command, e.g. "git merge"
	SkipConfirmation                                                         string // git command, e.g. "git rebase"
	GitOperationFailedTitle                                                  string // git command
	GitOperationNotStartedTitle                                              string
	InteractiveRebaseDropOutputPopUpTitle                                    string
	InteractiveRebaseDropping                                                string
	InteractiveRebaseDropMustHaveAtLeastOneSelectedError                     string
	InteractiveRebaseDropBaseCommitCannotBeAMergeCommit                      string
	InteractiveRebaseDropCommitCannotBeTheOldestCommit                       string
	InteractiveRebaseDropPositionMismatchError                               string
	InteractiveRebaseFeatureComingSoon                                       string
	ChooseInteractiveRebaseOption                                            string
}
