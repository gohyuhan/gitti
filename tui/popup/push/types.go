package push

import (
	"charm.land/bubbles/v2/list"
	"github.com/gohyuhan/gitti/api/git"
)

// ------------------------------------
//
//	ChoosePushTypePopUpModel holds the option list and the push target for the push
//	type selection popup. The list offers three choices: normal push, safe force-push
//	(--force-with-lease), and dangerous force-push (--force). While the target is not
//	chosen yet, Target is empty and the list offers the possible targets.
//
// ------------------------------------
type ChoosePushTypePopUpModel struct {
	PushOptionList list.Model
	Target         git.PushTarget
	IsConfigured   bool // the settings of the remote name the targets in the list
}

func (popUp *ChoosePushTypePopUpModel) FocusedList() *list.Model { return &popUp.PushOptionList }

// ------------------------------------
//
//	GitPushOptionItem carries the display name, command info string, and the
//	push type constant for a single push mode choice, or the target for a target choice
//	(its PushType is empty).
//
// ------------------------------------
type GitPushOptionItem struct {
	Name     string
	Info     string
	PushType string
	Target   git.PushTarget
}

func (i GitPushOptionItem) FilterValue() string {
	return i.Name
}

func (i GitPushOptionItem) OptionName() string        { return i.Name }
func (i GitPushOptionItem) OptionDescription() string { return i.Info }
