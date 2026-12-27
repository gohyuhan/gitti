package main

//                              ,----,       ,----,
//                            ,/   .`|     ,/   .`|
//    ,----..      ,---,    ,`   .'  :   ,`   .'  :   ,---,
//   /   /   \  ,`--.' |  ;    ;     / ;    ;     /,`--.' |
//  |   :     : |   :  :.'___,/    ,'.'___,/    ,' |   :  :
//  .   |  ;. / :   |  '|    :     | |    :     |  :   |  '
//  .   ; /--`  |   :  |;    |.';  ; ;    |.';  ;  |   :  |
//  ;   | ;  __ '   '  ;`----'  |  | `----'  |  |  '   '  ;
//  |   : |.' .'|   |  |    '   :  ;     '   :  ;  |   |  |
//  .   | '_.' :'   :  ;    |   |  '     |   |  '  '   :  ;
//  '   ; : \  ||   |  '    '   :  |     '   :  |  |   |  '
//  '   | '/  .''   :  |    ;   |.'      ;   |.'   '   :  |
//  |   :    /  ;   |.'     '---'        '---'     ;   |.'
//   \   \ .'   '---'                              '---'
//    `---`

// By Yu Han Goh <software engineer>
//               <site:     https://yuhangoh.com>
//               <github:   https://github.com/gohyuhan>
//               <linkedin: https://my.linkedin.com/in/yu-han-goh-209480200>

import (
	"fmt"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/api"
	"github.com/gohyuhan/gitti/cmd"
	"github.com/gohyuhan/gitti/config"
	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui"
	"github.com/gohyuhan/gitti/updater"
)

// ------------------------------------
//
//	Entry point of gitti: run the command line, which opens the TUI when no flag is given
//
// ------------------------------------
func main() {
	// the messages of the command line need the language of the settings
	config.InitGlobalSettingAndLanguage()

	repoPath, err := os.Getwd()
	if err != nil {
		fmt.Printf("%s: %v", i18n.LANGUAGEMAPPING.FailToGetCWD, err)
		os.Exit(1)
	}
	executor.InitCmdExecutor(repoPath)

	os.Exit(cmd.Execute(repoPath, os.Args[1:], func() { runTui(repoPath) }))
}

// ------------------------------------
//
//	Open the TUI for the repository at repoPath and return when the user quits
//
// ------------------------------------
func runTui(repoPath string) {
	// gitti don't support any bare repo at the moment
	if api.IsBareRepo() {
		fmt.Printf("%s", i18n.LANGUAGEMAPPING.GittiDoesNotSupportBareRepo)
		os.Exit(1)
	}

	// create the channel that will be the bring to emit update event back to main thread
	gitUpdateChannel := make(chan string, 32)
	tuiUpdateChannel := make(chan interface{}, 32)
	loggingUpdateChannel := make(chan string, 64)
	daemonUpdateChannel := make(chan string, 16)
	gittiLogging := logging.InitGittiLogging(settings.GITTICONFIGSETTINGS.MaxLogCount, loggingUpdateChannel, settings.GITTICONFIGSETTINGS.ShowXLog)

	// initialization
	gitOperations, gitRepoPathInfo := config.InitGitAndAPI(repoPath, gitUpdateChannel, gittiLogging, daemonUpdateChannel)

	// check for update if user allows it
	if settings.GITTICONFIGSETTINGS.AutoUpdate {
		updater.AutoUpdater()
	}

	lastMouseSignal := time.Now()
	mouseThrottleFrequency := 16 * time.Millisecond

	// throttle mouse messages to ~60Hz cap (~62.5 events/sec at 16ms)
	mouseThrottle := func(m tea.Model, msg tea.Msg) tea.Msg {
		if _, ok := msg.(tea.MouseClickMsg); ok {
			// clicks are discrete actions, dropping one loses user input
			return msg
		}
		if _, ok := msg.(tea.MouseMsg); ok {
			if time.Since(lastMouseSignal) < mouseThrottleFrequency {
				return nil // Drop the message entirely
			}
			lastMouseSignal = time.Now()
		}
		return msg
	}

	gittiAppModel := tui.NewGittiAppModel(tuiUpdateChannel, gitRepoPathInfo.TopLevelRepoPath, gitRepoPathInfo.RepoName, gitOperations, gittiLogging, daemonUpdateChannel, gitUpdateChannel)
	gitti := tea.NewProgram(
		gittiAppModel,
		tea.WithFilter(mouseThrottle),
	)

	tui.StartGitUpdateListener(gitti, gitUpdateChannel)
	tui.StartTuiUpdateListener(gitti, tuiUpdateChannel)
	tui.StartLoggingUpdateListener(gitti, loggingUpdateChannel)

	// start the Git Daemon
	if api.GITDAEMON != nil {
		api.GITDAEMON.Start()
	}

	if _, err := gitti.Run(); err != nil {
		if api.GITDAEMON != nil {
			api.GITDAEMON.Stop()
		}
		fmt.Printf("%s: %v", i18n.LANGUAGEMAPPING.TuiRunFail, err)
		os.Exit(1)
	}
}
