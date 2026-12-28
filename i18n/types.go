package i18n

// the kinds of a line of the feature instructions
const (
	TITLE = "TITLE"
	INFO  = "INFO"
	WARN  = "WARN"
)

// ActionText is what an action does: Hint for the hint line, and Help for the help popup when it says
// more.
type ActionText struct {
	Hint string
	Help string
}

// KeyText is a key that cannot be changed and what it does.
type KeyText struct {
	Key  string
	Text string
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
	FlagAnimation                string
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
	AnimationEnabled                 string
	AnimationDisabled                string
	AnimationSetError                string
	OneAnimationEnabled              string
	OneAnimationDisabled             string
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
	WindowTooSmall              string
	SearchNotFound              string
	CopyLinesSucceeded          string
	CopySentToTerminal          string
	PasteFailed                 string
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
	LogTitle                    string
	CherryPickTitle             string
	EditCherryPickTitle         string
	CherryPickOpsSelectionTitle string
	CherryPickApplyConfirmTitle string
	// for Key Bindings
	HintForCommitPopUp                                   string
	HintForAmendCommitPopUp                              string
	HintForAddRemotePromptPopUp                          string
	HintForChooseRemotePopUp                             string
	HintForChoosePushTypePopUp                           string
	HintForChooseCopyValuePopUp                          string
	HintForChooseNewBranchTypePopUp                      string
	HintForCreateNewBranchPopUp                          string
	HintForWorktreeAddNewWorktreePopUp                   string
	HintForWorktreeLockReasonInputPopUp                  string
	HintForWorktreeRemoveConfirmationPopUp               string
	HintForChooseSwitchBranchTypePopUp                   string
	HintForChooseGitPullTypePopUp                        string
	HintForConfirmPopUp                                  string
	HintForGitStashMessagePopUp                          string
	HintForGitDiscardTypeOptionPopUp                     string
	HintForGitResolveConflictOptionPopUp                 string
	HintForGitDiscardConfirmPromptPopUp                  string
	HintForGitCheckoutCommitFileConfirmPromptPopUp       string
	HintForGitStashConfirmPromptPopUp                    string
	HintForGitDeleteBranchConfirmPromptPopUp             string
	HintForCreateBranchBasedOnRemotePopUp                string
	HintForGitResetLatestCommitTypeOptionPopUp           string
	HintForGitResetLatestCommitConfirmPromptPopUp        string
	HintForGitResetToSelectedCommitTypeOptionPopUp       string
	HintForGitResetToSelectedCommitConfirmPromptPopUp    string
	HintForGitCherryPickOptionSelectionPopUp             string
	HintForGitCherryPickApplyConfirmPopUp                string
	HintForGitDiscardFileLineChangeConfirmPopUp          string
	HintForCreateTagPopUp                                string
	HintForCreateTagConfirmationPopUp                    string
	HintForChooseTagActionPopUp                          string
	HintForChooseDeleteTagOptionPopUp                    string
	HintForChoosePushTagOptionPopUp                      string
	HintForChooseFetchTagOptionPopUp                     string
	HintForRemoveRemoteConfirmationPopUp                 string
	HintForRemoteAsTrackingUpstreamConfirmationPopUp     string
	HintForEditRemotePromptPopUp                         string
	HintForGitRevertParentOptionSelectionPopUp           string
	HintForGitRevertConfirmationPopUp                    string
	HintForGitCherryPickFromRefLogApplyConfirmationPopUp string
	HintForGitRebaseBranchInputPopUp                     string
	HintForChooseRemoteBranchOptionPopUp                 string
	HintForChooseBranchOptionForMergePopUp               string
	HintForBlamePopUpFilePathSelection                   string
	HintForInteractiveRebaseOptionPopUp                  string
	HintForInteractiveRebaseFixupSquashSelectionPopUp    string
	HintForInteractiveRebaseFixupSquashCommitPopUp       string
	HintForInteractiveRebaseRewordSelectionPopUp         string
	HintForInteractiveRebaseRewordCommitPopUp            string
	HintForInteractiveRebaseDropSelectionPopUp           string
	HintScroll                                           string
	HintMarkMoreLines                                    string
	HintMoveLine                                         string
	HintUnstageFile                                      string
	HintClose                                            string
	HintCancel                                           string
	HintNo                                               string
	HintBackToFiles                                      string
	HintKeepFilter                                       string
	HintClearFilter                                      string
	KeyNotSet                                            string
	KeyFileProblems                                      string
	FlagKeys                                             string
	FlagDoctor                                           string
	HelpKeyFile                                          string
	HelpKeyWarnings                                      string
	KeyFile                                              KeyFileText
	HintTypeBranchFilter                                 string
	HintTypeFileFilter                                   string
	Actions                                              map[string]ActionText // by the name of the action in keybinding.json
	ModeTitles                                           map[string]string     // by the name of the mode in keybinding.json
	HelpNotes                                            []string
	HelpFixedKeys                                        []KeyText
	// -----------------
	//  For Pop Up
	// -----------------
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
	PushTargetConfiguredTitle      string
	PushTargetConfigured           string
	PushNotOnABranch               string
	PushNoCommitYet                string
	PushSafetyCheckFailed          string // error
	PushStoppedExcluded            string // remote, remote branch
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
	GitDeleteBranchCounting      string
	GitDeleteBranchLosesNothing  string
	GitDeleteBranchCountFailed   string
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
	ChooseInteractiveRebaseOption                                            string
}

// KeyFileText holds what gitti says about the user's keybinding.json.
type KeyFileText struct {
	Entry string // a mode, a key and what is wrong with it
	Line  string

	// why the file is not used
	Version             string
	UnknownMode         string
	UnknownAction       string
	OtherMode           string
	SameKey             string
	ForceQuit           string
	TypesCharacter      string
	UnknownKey          string
	KeySequence         string
	SpaceKey            string
	ShiftCharacter      string
	Uppercase           string
	NeedsKey            string
	NeedsKeyWhileTyping string
	TakenFirst          string

	// what may surprise the user
	TakenIn     string
	NeverRuns   string
	Hides       string
	NoKey       string
	ConfirmsToo string
	SentAs      string
	RarelySent  string

	SeeDoctor string
	NoFile    string
	Fine      string
	InUse     string
}
