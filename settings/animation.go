package settings

// The names of the animations, as they are written in the settings and after --animation
const (
	AnimationStage        = "stage"
	AnimationCopy         = "copy"
	AnimationCommit       = "commit"
	AnimationPush         = "push"
	AnimationForcePush    = "force-push"
	AnimationPull         = "pull"
	AnimationMerge        = "merge"
	AnimationRebase       = "rebase"
	AnimationReset        = "reset"
	AnimationSwitchBranch = "switch"
	AnimationCreate       = "create"
	AnimationStash        = "stash"
	AnimationStashPop     = "pop"
	AnimationDelete       = "delete"
)

// AnimationNames are the animations that can be turned off one by one
var AnimationNames = []string{
	AnimationStage, AnimationCopy, AnimationCommit, AnimationPush, AnimationForcePush, AnimationPull, AnimationMerge,
	AnimationRebase, AnimationReset, AnimationSwitchBranch, AnimationCreate, AnimationStash, AnimationStashPop, AnimationDelete,
}
