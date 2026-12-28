package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/gohyuhan/gitti/api"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/keymap"
)

// ------------------------------------
//
//	Set the application language code for i18n and persist to config
//
// ------------------------------------
func SetLanguage(langCode string) (string, error) {
	if !i18n.IsLanguageCodeSupported(langCode) {
		return "", fmt.Errorf(i18n.LANGUAGEMAPPING.LanguageNotSupportedPanic, langCode, i18n.SUPPORTED_LANGUAGE_CODE)
	}
	return save(func(s *settings.GittiConfigSettings) { s.LanguageCode = strings.ToUpper(langCode) },
		fmt.Sprintf(i18n.LANGUAGEMAPPING.LanguageSet, langCode))
}

// ------------------------------------
//
//	Set the default git init branch name only for gitti
//
// ------------------------------------
func SetInitBranch(branchName string) (string, error) {
	return save(func(s *settings.GittiConfigSettings) { s.GitInitDefaultBranch = branchName },
		fmt.Sprintf(i18n.LANGUAGEMAPPING.GittiDefaultBranchSet, branchName))
}

// ------------------------------------
//
//	Set the auto-update configuration and persist to config
//
// ------------------------------------
func SetAutoUpdate(autoUpdate string) (string, error) {
	return setSwitch(autoUpdate, func(s *settings.GittiConfigSettings, isOn bool) { s.AutoUpdate = isOn }, i18n.LANGUAGEMAPPING.UpdaterAutoUpdaterEnable,
		i18n.LANGUAGEMAPPING.UpdaterAutoUpdaterDisable, i18n.LANGUAGEMAPPING.UpdaterAutoUpdaterSetError)
}

// ------------------------------------
//
//	Set the default git init branch name for both gitti and git
//
// ------------------------------------
func SetGlobalInitBranch(branchName string, cwd string) (string, error) {
	if err := git.SetGitInitDefaultBranch(branchName, cwd); err != nil {
		return "", err
	}
	return save(func(s *settings.GittiConfigSettings) { s.GitInitDefaultBranch = branchName },
		fmt.Sprintf(i18n.LANGUAGEMAPPING.GittiDefaultAndGitDefaultBranchSet, branchName))
}

// ------------------------------------
//
//	Set the max commit log count to be retrieved and displayed
//
// ------------------------------------
func SetMaxCommitLogCount(maxCommitLogCount int) (string, error) {
	if maxCommitLogCount < 10 {
		return "", errors.New(i18n.LANGUAGEMAPPING.MaxCommitLogCountSetError)
	}
	return save(func(s *settings.GittiConfigSettings) { s.MaxCommitLogCount = maxCommitLogCount },
		fmt.Sprintf(i18n.LANGUAGEMAPPING.MaxCommitLogCountSet, maxCommitLogCount))
}

// ------------------------------------
//
//	Set the max reflog count to be retrieved and displayed
//
// ------------------------------------
func SetMaxRefLogCount(maxRefLogCount int) (string, error) {
	if maxRefLogCount < 10 {
		return "", errors.New(i18n.LANGUAGEMAPPING.MaxRefLogCountSetError)
	}
	return save(func(s *settings.GittiConfigSettings) { s.MaxRefLogCount = maxRefLogCount },
		fmt.Sprintf(i18n.LANGUAGEMAPPING.MaxRefLogCountSet, maxRefLogCount))
}

// ------------------------------------
//
//	Set the override for signing UI suspend behavior and persist to config
//
// ------------------------------------
func SetOverrideSigningUISuspend(override string) (string, error) {
	return setSwitch(override, func(s *settings.GittiConfigSettings, isOn bool) { s.OverrideSigningUISuspend = isOn }, i18n.LANGUAGEMAPPING.OverrideSigningUISuspendEnabled,
		i18n.LANGUAGEMAPPING.OverrideSigningUISuspendDisabled, i18n.LANGUAGEMAPPING.OverrideSigningUISuspendSetError)
}

// ------------------------------------
//
//	Turn all animations on or off with "true" or "false", or one of them with "push=false", and
//	persist to config
//
// ------------------------------------
func SetAnimation(animation string) (string, error) {
	text := i18n.LANGUAGEMAPPING
	names := strings.Join(settings.AnimationNames, ", ")
	name, value, isOne := strings.Cut(strings.ToLower(animation), "=")
	if !isOne {
		return setSwitch(animation, func(s *settings.GittiConfigSettings, isOn bool) { s.Animation = isOn }, text.AnimationEnabled,
			text.AnimationDisabled, fmt.Sprintf(text.AnimationSetError, names))
	}
	if !slices.Contains(settings.AnimationNames, name) {
		return "", fmt.Errorf(text.AnimationSetError, names)
	}
	return setSwitch(value, func(s *settings.GittiConfigSettings, isOn bool) {
		off := slices.DeleteFunc(slices.Clone(s.AnimationsOff), func(other string) bool { return other == name })
		if !isOn {
			off = append(off, name)
		}
		s.AnimationsOff = off
	}, fmt.Sprintf(text.OneAnimationEnabled, name), fmt.Sprintf(text.OneAnimationDisabled, name), fmt.Sprintf(text.AnimationSetError, names))
}

// ------------------------------------
//
//	Set the ffMerge behaviour (ff or non ff for merge ops) and persist to config
//
// ------------------------------------
func SetFfMerge(ffMerge string) (string, error) {
	return setSwitch(ffMerge, func(s *settings.GittiConfigSettings, isOn bool) { s.FfMerge = isOn }, i18n.LANGUAGEMAPPING.FfMergeEnabled,
		i18n.LANGUAGEMAPPING.FfMergeDisabled, i18n.LANGUAGEMAPPING.FfMergeSetError)
}

// ------------------------------------
//
//	Enable or disable commit graph write and persist to config
//
// ------------------------------------
func SetAllowCommitGraphWrite(allow string) (string, error) {
	return setSwitch(allow, func(s *settings.GittiConfigSettings, isOn bool) { s.AllowCommitGraphWrite = isOn }, i18n.LANGUAGEMAPPING.AllowCommitGraphWriteEnabled,
		i18n.LANGUAGEMAPPING.AllowCommitGraphWriteDisabled, i18n.LANGUAGEMAPPING.AllowCommitGraphWriteSetError)
}

// ------------------------------------
//
//	Save an on/off setting given as "true" or "false" in any letter case
//
// ------------------------------------
func setSwitch(value string, change func(s *settings.GittiConfigSettings, isOn bool), enabled string, disabled string, invalid string) (string, error) {
	switch strings.ToLower(value) {
	case "true":
		return save(func(s *settings.GittiConfigSettings) { change(s, true) }, enabled)
	case "false":
		return save(func(s *settings.GittiConfigSettings) { change(s, false) }, disabled)
	}
	return "", errors.New(invalid)
}

// ------------------------------------
//
//	Save a changed setting and return the text for success, or why it could not be saved
//
// ------------------------------------
func save(change func(*settings.GittiConfigSettings), success string) (string, error) {
	if err := settings.Update(change); err != nil {
		return "", fmt.Errorf(i18n.LANGUAGEMAPPING.SettingNotSaved, err)
	}
	return success, nil
}

// ------------------------------------
//
//	Set the maximum number of log entries to retain and persist to config
//
// ------------------------------------
func SetMaxLogCount(maxLog int) (string, error) {
	if shown := settings.GITTICONFIGSETTINGS.ShowXLog; maxLog < shown {
		return "", fmt.Errorf(i18n.LANGUAGEMAPPING.MaxLogCountSetError, shown, shown)
	}
	return save(func(s *settings.GittiConfigSettings) { s.MaxLogCount = maxLog },
		fmt.Sprintf(i18n.LANGUAGEMAPPING.MaxLogCountSet, maxLog))
}

// ------------------------------------
//
//	Set the number of latest log entries to display in the log component and persist to config
//
// ------------------------------------
func SetShowXLog(x int) (string, error) {
	if x < 1 {
		return "", errors.New(i18n.LANGUAGEMAPPING.ShowXLogTooSmall)
	}
	if kept := settings.GITTICONFIGSETTINGS.MaxLogCount; x > kept {
		return "", fmt.Errorf(i18n.LANGUAGEMAPPING.ShowXLogSetError, kept, kept)
	}
	return save(func(s *settings.GittiConfigSettings) { s.ShowXLog = x },
		fmt.Sprintf(i18n.LANGUAGEMAPPING.ShowXLogSet, x))
}

// ------------------------------------
//
//	Initialize git verification, repo path resolution, and all API operations
//
// ------------------------------------
func InitGitAndAPI(repoPath string, updateChannel chan string, gittiLogging *logging.GittiLogging, daemonUpdateChannel chan string) (*api.GitOperations, api.GitRepoPath) {
	// check if git is installed in system if not, exit(1)
	api.IsGitInstalled(repoPath)
	// check if the user repo is git inited, is not prompt user to init it
	gitRepoPathInfo := api.IsRepoGitInitialized(repoPath)
	// after we successfully get the gitRepoPathInfo back we need to update the current cmd executor dir
	executor.GittiCmdExecutor.UpdateRepoPath(gitRepoPathInfo.TopLevelRepoPath)
	// various initialization
	gitOperations := api.InitGitOperations(gitRepoPathInfo.AbsoluteGitRepoPath, gitRepoPathInfo.AbsoluteWorktreePath, updateChannel, gittiLogging)
	api.InitGitDaemon(gitRepoPathInfo.RepoMainGitDirPath, updateChannel, gitOperations, settings.GITTICONFIGSETTINGS.AllowCommitGraphWrite, daemonUpdateChannel, gittiLogging)

	return gitOperations, gitRepoPathInfo
}

// ------------------------------------
//
//	Load settings from config file, initialize language mapping and load the user's keys.
//	Exits with the reason when the settings file cannot be read.
//
// ------------------------------------
func InitGlobalSettingAndLanguage() {
	if err := settings.InitOrReadConfig(); err != nil {
		fmt.Fprintf(os.Stderr, "gitti: %v\n", err)
		os.Exit(1)
	}
	i18n.InitGittiLanguageMapping(settings.GITTICONFIGSETTINGS.LanguageCode)
	if path, err := settings.ConfigFilePath(keymap.FileName); err == nil {
		keymap.Load(path)
	}
}

// ------------------------------------
//
//	Return every key with its mode and action. The problems of the user's keybinding.json are the error.
//
// ------------------------------------
func ListKeys() (string, error) {
	text := i18n.LANGUAGEMAPPING
	list := keymap.Current.List(func(action keymap.Action) string {
		return keymap.Current.Fill(text.DescribeAction(string(action)), text.KeyNotSet)
	})
	if problems := keymap.Current.Problems; len(problems) > 0 {
		return list, fmt.Errorf("%s:\n%s", text.KeyFileProblems, strings.Join(problems, "\n"))
	}
	return list, nil
}

// ------------------------------------
//
//	Check the user's keybinding.json: "fail" is why gitti does not use it, "warn" is what may surprise
//	the user. Only a file that is not used is an error.
//
// ------------------------------------
func CheckKeys() (string, error) {
	text := i18n.LANGUAGEMAPPING
	path, err := settings.ConfigFilePath(keymap.FileName)
	if err != nil {
		return "", err
	}
	report := path
	for _, problem := range keymap.Current.Problems {
		report += "\n[fail] " + problem
	}
	for _, warning := range keymap.Current.Warnings {
		report += "\n[warn] " + warning
	}
	_, statErr := os.Stat(path)
	switch {
	case len(keymap.Current.Problems) > 0:
		return report, errors.New(text.KeyFileProblems)
	case errors.Is(statErr, fs.ErrNotExist):
		return report + "\n[ok] " + text.KeyFile.NoFile, nil
	case len(keymap.Current.Warnings) > 0:
		return report + "\n" + text.KeyFile.InUse, nil
	}
	return report + "\n[ok] " + text.KeyFile.Fine, nil
}

// ------------------------------------
//
//	Interactive CLI menu to select and persist the default editor
//
// ------------------------------------
func ChooseAndSetEditor() (string, error) {
	editors := []string{
		"Vim",
		"Neovim",
		"Nano",
		"VSCode",
		"Zed",
		"Cursor",
		"Windsurf",
		"Antigravity",
	}

	// 1. Print the menu
	lipgloss.Println(i18n.LANGUAGEMAPPING.EditorTitle)
	lipgloss.Println(i18n.LANGUAGEMAPPING.EditorDescription)
	for i, name := range editors {
		fmt.Printf("[%d] %s\n", i+1, name)
	}
	fmt.Print(i18n.LANGUAGEMAPPING.EditorInstruction)

	// 2. Read input
	var selection int
	_, err := fmt.Scan(&selection)

	// 3. Validate input
	if err != nil || selection < 1 || selection > len(editors) {
		return "", errors.New(i18n.LANGUAGEMAPPING.EditorSetError)
	}

	// 4. Map to internal value
	choice := editors[selection-1]
	fmt.Printf("Selected: %s\n", choice)

	// Save the result to your config
	return save(func(s *settings.GittiConfigSettings) { s.Editor = strings.ToLower(choice) },
		strings.TrimSuffix(fmt.Sprintf(i18n.LANGUAGEMAPPING.EditorSetSuccess, choice), "\n"))
}
