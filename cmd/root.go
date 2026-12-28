// Package cmd is the command line of gitti.
package cmd

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/gohyuhan/gitti/config"
	"github.com/gohyuhan/gitti/constant"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/updater"
)

// Exit codes of gitti
const (
	exitOk     = 0
	exitFailed = 1
	exitUsage  = 2
)

// failedError is the failure of an action, in contrast to a wrong use of the command line.
type failedError struct{ error }

// switchValue is a bool flag that the help lists as --name, not as --name[=true|false].
type switchValue struct{ pflag.Value }

// ------------------------------------
//
//	Run gitti with the arguments of the command line and return the exit code. runTui is called
//	when no flag asks for anything else.
//
// ------------------------------------
func Execute(repoPath string, args []string, runTui func()) int {
	// opening gitti from the Windows Explorer starts the TUI, like opening it from a terminal
	cobra.MousetrapHelpText = ""

	root := newRootCommand(repoPath, runTui)
	root.SetArgs(withDoubleDashes(root, args))
	err := root.Execute()
	if err == nil {
		return exitOk
	}
	fmt.Fprintln(root.ErrOrStderr(), err)
	var failed failedError
	if errors.As(err, &failed) {
		return exitFailed
	}
	return exitUsage
}

// ------------------------------------
//
//	Build the gitti command. Each flag does one thing and exits; only --global belongs to another flag.
//
// ------------------------------------
func newRootCommand(repoPath string, runTui func()) *cobra.Command {
	text := i18n.LANGUAGEMAPPING
	root := &cobra.Command{
		Use:           "gitti",
		Short:         text.CommandDescription,
		Version:       constant.APPVERSION,
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.SetVersionTemplate("{{.Version}}\n")

	flags := root.Flags()
	flags.SortFlags = false
	flags.Bool("version", false, text.FlagVersion)
	actions := map[string]func() (string, error){}

	setText := func(name string, usage string, set func(string) (string, error)) {
		value := flags.String(name, "", usage)
		actions[name] = func() (string, error) {
			if *value == "" {
				return "", fmt.Errorf(text.FlagNeedsValue, name)
			}
			return set(*value)
		}
	}
	setNumber := func(name string, usage string, set func(int) (string, error)) {
		value := flags.Int(name, 0, usage)
		actions[name] = func() (string, error) { return set(*value) }
	}

	run := func(name string, usage string, action func() (string, error)) {
		flags.Bool(name, false, usage)
		actions[name] = action
	}

	setText("language", text.FlagLangCode, config.SetLanguage)
	setText("init-dbranch", text.FlagInitDefaultBranch, func(branch string) (string, error) {
		if isGlobal, _ := flags.GetBool("global"); isGlobal {
			return config.SetGlobalInitBranch(branch, repoPath)
		}
		return config.SetInitBranch(branch)
	})
	flags.Bool("global", false, text.FlagGlobal)
	setText("auto-update", text.FlagAutoUpdate, config.SetAutoUpdate)
	run("update", text.FlagUpdate, func() (string, error) {
		updater.Update()
		return "", nil
	})
	run("editor", text.FlagEditor, config.ChooseAndSetEditor)
	run("keys", text.FlagKeys, config.ListKeys)
	run("doctor", text.FlagDoctor, config.CheckKeys)
	setNumber("max-commit-log-count", text.FlagMaxCommitLogCount, config.SetMaxCommitLogCount)
	setNumber("max-reflog-count", text.FlagMaxRefLogCount, config.SetMaxRefLogCount)
	setText("allow-commit-graph-write", text.FlagAllowCommitGraphWrite, config.SetAllowCommitGraphWrite)
	setNumber("max-log-count", text.FlagMaxLogCount, config.SetMaxLogCount)
	setNumber("show-x-log", text.FlagShowXLog, config.SetShowXLog)
	setText("override-signing-ui-suspend", text.FlagOverrideSigningUISuspend, config.SetOverrideSigningUISuspend)
	setText("ff-merge", text.FlagFfMerge, config.SetFfMerge)
	setText("animation", text.FlagAnimation, config.SetAnimation)

	root.InitDefaultHelpFlag()
	flags.VisitAll(func(flag *pflag.Flag) {
		if flag.Value.Type() == "bool" {
			flag.Value = switchValue{flag.Value}
		}
	})

	root.RunE = func(command *cobra.Command, _ []string) error {
		var given []string
		flags.Visit(func(flag *pflag.Flag) {
			isTurnedOff := flag.Value.Type() == "bool" && flag.Value.String() == "false"
			if !isTurnedOff && flag.Name != "global" {
				given = append(given, flag.Name)
			}
		})
		if isGlobal, _ := flags.GetBool("global"); isGlobal && !flags.Changed("init-dbranch") {
			return errors.New(text.FlagGlobalAlone)
		}

		switch len(given) {
		case 0:
			runTui()
			return nil
		case 1:
			message, err := actions[given[0]]()
			if message != "" || err == nil {
				fmt.Fprintln(command.OutOrStdout(), message)
			}
			if err != nil {
				return failedError{err}
			}
			return nil
		default:
			return fmt.Errorf(text.FlagsOneAtATime, "--"+strings.Join(given, ", --"))
		}
	}
	return root
}

// ------------------------------------
//
//	Accept the flags with a single dash too, such as -version or -language=en
//
// ------------------------------------
func withDoubleDashes(root *cobra.Command, args []string) []string {
	args = slices.Clone(args)
	for i, arg := range args {
		if arg == "--" {
			break
		}
		name, isSingle := strings.CutPrefix(arg, "-")
		name, _, _ = strings.Cut(name, "=")
		if isSingle && len(name) > 1 && root.Flags().Lookup(name) != nil {
			args[i] = "-" + arg
		}
	}
	return args
}
