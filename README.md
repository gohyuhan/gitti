<p align="center">
  <img src="assets/gitti.png" alt="gitti logo" width="150">
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/github/v/release/gohyuhan/gitti?style=for-the-badge" alt="Release">
  <img src="https://img.shields.io/github/license/gohyuhan/gitti?style=for-the-badge" alt="License">
  <img src="https://img.shields.io/github/actions/workflow/status/gohyuhan/gitti/release.yml?style=for-the-badge&label=Release" alt="Release">
</p>

<p align="center">
  <strong>A fast, lightweight terminal UI for Git operations that keeps you in your flow.</strong><br>
</p>

# Gitti

A fast, lightweight terminal UI for Git operations that keeps you in your flow.

![Demo](assets/demo.gif)

## Requirements

- **Git 2.36+**
- On Linux, **xclip**, **xsel**, or **wl-clipboard** for clipboard support

## Description

Gitti is a visual Git client built for developers who live in the terminal. It provides an intuitive TUI (Terminal User Interface) for common Git operations without the overhead of traditional GUI applications or the verbosity of CLI commands.

## Why Gitti?

Gitti is built for terminal-focused developers who need visual Git operations without breaking their flow. Traditional GUI clients like GitHub Desktop offer great interfaces but consume significant RAM and force context switching that disrupts your coding rhythm. Pure CLI commands are powerful but lack visual context for reviewing changes and managing branches. Born from personal need while working in Neovim, Gitti bridges this gap by bringing an intuitive, lightweight TUI directly into your terminal, no window management, no context switching, just seamless Git operations with visual clarity. Plus, it's universal with built-in support for English, Japanese, Simplified & Traditional Chinese.

## Features

- 🌳 **Branch Management** - View, switch, rename, and manage branches with ease
- 📝 **Interactive Staging** - Visually select and stage files, including line-level staging and unstaging
- 🚫 **Ignore Untracked Files** - Press `i` in the files panel to add an exact rule to the nearest `.gitignore`
- 🔍 **Diff Viewer** - Review changes in color, with the words that changed inside a line highlighted
- 💬 **Commit Interface** - Write commits with a dedicated UI
- 🚀 **Push/Pull Operations** - Manage remote operations seamlessly
- 🔄 **Merge** - Merge branches with configurable fast-forward options and signing support
- 💿 **Changes Stash Operations** - Manage stash operations seamlessly
- 🔀 **Conflict Resolution** - Detect and resolve merge conflicts with interactive options
- 🍒 **Cherry-pick** - Apply individual commits across branches
- ↩️ **Git Reset** - Hard, soft, and mixed reset support
- 🔙 **Revert Commit** - Revert commits safely
- 🏷️ **Tag Management** - Create and manage Git tags
- 🌐 **Remote Management** - View and manage remotes
- 📡 **Manual Fetch** - Trigger fetch all on demand
- 🔏 **Commit & Tag Signing** - GPG and SSH signing support
- 📊 **Commit Log & Branch Graph** - Visualize commit history with a branching graph (`●` commit, `◎` merge, `◆` first commit, `⋯` more lines than fit); press Enter to drill down into touched files, view individual file diffs, checkout (`c`), or discard (`d`) changes
- 🔎 **Reflog** - Browse and restore from Git reference logs
- 🫵 **Git Blame** - View line-by-line blame with commit author and message
- 🔦 **List Filtering** - Filter the branch, tag, remote, worktree, file, commit log, commit files, reflog, and stash lists with `F`
- 📋 **Copy Popup** - Press `y` to copy details from a selected branch, tag, remote, worktree, file, commit, reflog entry, or stash
- 🕹️ **Interactive Rebase** - Drop, reword, fixup, and squash commits interactively
- 📦 **Basic Submodule Support** - Work with Git submodules in your repositories
- 🌲 **Worktree Management** - Add, switch, remove, prune, and lock/unlock Git worktrees
- 🪵 **Logging & Log Export** - Built-in logging panel with log export capability
- 🌍 **Multi-language Support** - English, Japanese, 简体中文, 繁體中文
- ⚡ **Real-time Updates** - File system monitoring for instant status updates
- ⌨️ **Keyboard-driven** - Efficient navigation without touching the mouse
- 🎛️ **Your Own Keys** - Keep the default keys, or give any action another key in `keybinding.json`. The hints and the help show your keys, and `gitti --doctor` finds clashes
- 🖱️ **Mouse Support** - Click panels, tabs, rows and inputs, double click instead of `enter`, scroll what is under the mouse, and drag the border between the left and the right panels
- 📋 **Copy Text** - Drag over a diff, the log or an output to copy it, or press `v`, move and press `y`. It also works over SSH if your terminal allows it
- 🔎 **Search in Texts** - Press `/` in the details, the log or an output to search it, then `n` and `N` for the next and the previous match
- 📐 **Any Window Size** - The panels rearrange down to a window of 20x6, and `z` shows only the selected one

## Installation

### Linux

```bash
curl --proto "=https" -sSfL https://github.com/gohyuhan/gitti/releases/latest/download/install.sh | bash
```

### macOS (curl or homebrew)

```bash
curl --proto "=https" -sSfL https://github.com/gohyuhan/gitti/releases/latest/download/install.sh | bash

# via homebrew
# Add the tap (once)
brew tap gohyuhan/gitti

# Install latest
brew update && brew install gitti
```

### Windows (PowerShell or scoop)

```powershell
powershell -c "irm https://github.com/gohyuhan/gitti/releases/latest/download/install.ps1 | iex"

# via scoop
# Add the bucket (once)
scoop bucket add gitti https://github.com/gohyuhan/scoop-gitti

# Install latest
scoop update; scoop install gitti
```

### Go Install

If you have Go installed, you can install Gitti directly:

```bash
go install github.com/gohyuhan/gitti@latest
```

## Uninstall & Cleanup

### macOS (Homebrew)

```bash
# 1. Uninstall + remove ALL versions
brew uninstall --force gitti

# 2. Remove the tap
brew untap gohyuhan/gitti

# 3. Delete the binary directly (in case it's not a symlink or brew missed it)
rm -f /opt/homebrew/bin/gitti
rm -f /usr/local/bin/gitti

# 4. Delete the entire Cellar folder for gitti (old kegs)
rm -rf /opt/homebrew/Cellar/gitti
rm -rf /usr/local/Cellar/gitti

# 5. Delete any leftover symlinks
rm -rf /opt/homebrew/opt/gitti
rm -rf /usr/local/opt/gitti

# 6. Delete all cached downloads for gitti
rm -rf ~/Library/Caches/Homebrew/gitti*
rm -rf ~/Library/Caches/Homebrew/downloads/*gitti*
```

### Windows (Scoop)

```powershell
# 1. Uninstall the app (all versions)
scoop uninstall gitti 2>$null

# 2. Remove the bucket
scoop bucket rm gitti 2>$null

# 3. Delete the app folder completely (including shims + persist)
rm -r -force "$env:USERPROFILE\scoop\apps\gitti" 2>$null

# 4. Delete the bucket clone
rm -r -force "$env:USERPROFILE\scoop\buckets\gitti" 2>$null

# 5. Delete all cached installers for gitti
scoop cache rm "gitti*" 2>$null
```

### Manual Installation (curl / powershell)

#### macOS / Linux

```bash
# Remove binary (if installed via curl)
sudo rm -f /usr/local/bin/gitti
```

#### Windows

```powershell
# Remove binary and directory
Remove-Item -Path "$env:LOCALAPPDATA\gitti" -Recurse -Force
```

### Configuration Cleanup

To completely remove Gitti's configuration files:

#### macOS

```bash
rm -rf "$HOME/Library/Application Support/gitti"
```

#### Linux

```bash
rm -rf "$HOME/.config/gitti"
```

#### Windows

```powershell
Remove-Item -Path "$env:APPDATA\gitti" -Recurse -Force
```

## Quick Start

Launch Gitti in any Git repository:

```bash
gitti
```

### Configuration

Set your preferred language:

```bash
gitti --language en    # English
gitti --language ja    # Japanese
gitti --language zh-hans  # Simplified Chinese
gitti --language zh-hant  # Traditional Chinese
```

Configure default branch for new repositories:

```bash
# For gitti only
gitti --init-dbranch main

# For global Git configuration that will be set to gitti and system git
gitti --init-dbranch main --global
```

Show the version or update Gitti:

```bash
gitti --version            # Print the installed version
gitti --update             # Update to the latest version
gitti --auto-update false  # Turn off the check for a new version on launch (default: true)
```

Choose the editor that Gitti opens files and the repo with (pick from a numbered list):

```bash
gitti --editor
```

Commit log and reflog:

```bash
gitti --max-commit-log-count 5000       # Max commit log entries to load (default: 2500)
gitti --max-reflog-count 5000           # Max reflog entries to load (default: 2500)
gitti --allow-commit-graph-write false  # Turn off commit-graph writes that speed up the log on large repos (default: true)
```

Log panel:

```bash
gitti --max-log-count 500  # Max Gitti log entries to keep (default: 300)
gitti --show-x-log 5       # Log entries shown in the log panel (default: 3, must not exceed --max-log-count)
```

Merge and signing:

```bash
gitti --ff-merge true                     # Fast-forward merge, no merge commit (default: false)
gitti --animation false                   # Turn all animations off (default: true)
gitti --animation push=false              # Turn one animation off; the names are in the table below (default: all on)
gitti --override-signing-ui-suspend true  # Do not suspend the UI for signing (default: false)
```

Animations:

| Name | Played when | What you see |
| --- | --- | --- |
| `commit` | commit, amend, reword, cherry-pick | sparks gather and become the new commit |
| `push` | push of a branch or a tag | a rocket takes off |
| `force-push` | force push | a meteor hits |
| `pull` | pull, fetch of tags | commit hashes rain down |
| `merge` | merge | two strands become one |
| `rebase` | rebase, fixup and squash | a wave rolls over |
| `reset` | reset, revert, abort | time runs back |
| `switch` | switch to a branch or a tag | the stars fly past |
| `create` | new branch, tag or worktree | a branch grows and blooms |
| `stash` | stash | a vortex takes the changes in |
| `pop` | pop or apply of a stash | the vortex lets them out |
| `delete` | delete, drop or discard | an explosion |
| `stage` | stage, unstage | a green glow over a staged file, a red one the other way over an unstaged file |
| `copy` | copied text | a glow over the text |

An animation is played after the action succeeded, inside the open popup or the selected panel. It never blocks a key.

Only turn on `--override-signing-ui-suspend` if signing needs no passphrase or another tool enters it for you.

### Keys

To change keys, create `keybinding.json` in the configuration folder of gitti:

- macOS: `~/Library/Application Support/gitti/keybinding.json`
- Linux: `~/.config/gitti/keybinding.json`
- Windows: `%APPDATA%\gitti\keybinding.json`

Each entry ties a key to an action in a mode. A mode is a panel, a kind of popup or a state, such as `files`, `popup` or `marking`:

```json
{
  "version": 1,
  "modes": {
    "everywhere": { "ctrl+o": "push", "p": "none" },
    "files": { "x": "discard-file", "d": "none" },
    "form": { "ctrl+s": "submit" }
  }
}
```

```bash
gitti --keys    # List every mode, key and action
gitti --doctor  # Check the file for problems and clashes
```

- The keys that the file does not name keep their action. `none` removes a key.
- The keys of the focused panel win over the keys of `everywhere`. A panel mode also accepts the actions of `everywhere`.
- Write keys as `x`, `X`, `f5`, `space`, `enter`, `esc`, `tab`, `up`, `pgdown`, `ctrl+x`, `alt+x` or `shift+tab`. Many terminals cannot send keys such as `ctrl+shift+x`, `ctrl+1`, `ctrl+enter` or `super+x`; the doctor warns about them. For `alt` keys in the macOS Terminal, turn on "Use Option as Meta key" in the keyboard settings of the profile.
- While you type, only keys that type no character run an action.
- `ctrl+c` always quits gitti.
- gitti reads the file when it starts. After a change, start gitti again.

The doctor reports two kinds of findings:

- `[fail]`: a mistake, such as an unknown action, or a change that would leave you stuck, such as a popup that no key closes. gitti then uses the default keys, and shows the mistake when it starts.
- `[warn]`: gitti uses the file, but a key may surprise you. For example, another mode uses the key first, an action lost its only key, or the same key opens a question and confirms it.

Each flag above runs, then exits without opening the TUI. Pass one flag per command. The only pair is `--init-dbranch` with `--global`.

List every flag:

```bash
gitti --help
```

Complete flags with the tab key (`gitti completion --help` shows how to set it up for bash, zsh, fish and PowerShell):

```bash
gitti completion zsh
```

## Changelog

### [v0.11.0]

- feature: open the files of a commit with `enter` in the commit log, view the diff of each file, check a file out with `c` or discard its changes with `d` (#89)
- feature: switch to a tag with `enter`, or create a branch from it with `n` in the tag list (#90)
- feature: search in the details, the log and popup texts with `/`, then `n` and `N`
- feature: mark and copy text with the mouse, or with `v` and `y`
- feature: click popups, tabs and inputs, double click instead of `enter`, and drag the border between the left and the right panels
- feature: scroll every list and text by page, to its ends and with the mouse wheel
- feature: highlight the words that changed inside a line of a diff
- feature: new commit graph in which every line leads to its commit
- feature: show the latest commits of the selected branch
- feature: animations for git actions, turn all or single ones off with `--animation`
- feature: support terminal sizes down to 20x6, and show only the selected panel with `z`
- feature: remember the width of the left panels
- feature: show how to continue, abort or skip a paused git operation, and the reason of git when an operation fails
- feature: ask before aborting or skipping a git operation, before dropping commits in an interactive rebase, and before deleting a branch with commits found nowhere else
- feature: mark a file as resolved after accepting ours or theirs
- feature: stash right after entering the message, without a confirmation
- feature: `--help` lists every flag, and `gitti completion` completes flags in bash, zsh, fish and PowerShell
- optimize: draw only what changed, and refresh only the panels that a change in the repository affects
- fix: push to the destination that the git settings name, and ask where to push when the upstream branch has another name
- fix: stop a safe force push that would delete commits you have not seen
- fix: interactive rebase no longer loses commits that a merge brought in (#91)
- fix: stage and discard single lines in files with CRLF line endings, without a trailing newline, or with custom git diff settings
- fix: stash both names of a renamed file
- fix: use the branch when a tag has the same name
- fix: keep `--auto-update` and `--allow-commit-graph-write` turned off after a restart
- fix: report a broken settings file instead of resetting it
- fix: let a cancelled git command clean up its lock files
- fix: send no escape sequences of a repository to the terminal
- fix: accept pasted text in every input
- fix: many more fixes in branch, tag, remote, stash, conflict and worktree operations (#91, #92)
- other: build with Go 1.27.5 and update all dependencies
- other: run all checks and tests on Linux, macOS and Windows before each release

### [v0.10.0]

- feature: filter remote branch choices by typing (#82)
- refactor: use one text input for list filters beside the list counter (#83)
- feature: rename a local branch with `e` in the branch panel
- fix: file paths with spaces or non-ASCII characters now work in the files panel
- feature: copy selected row details to the clipboard with `y` in all eight list panels
- feature: ignore an untracked file with `i` in the files panel, using the nearest `.gitignore`

### [v0.9.0]

- feature: list filtering with `F` for the branch, tag, remote, worktree, file, commit log, reflog, and stash lists
- feature: mouse click to focus a panel or select a list item
- other: split keybindings into their own files
- other: update release CI for the Node.js 20 actions deprecation

### [v0.8.0]

- feature: worktree management
  - list and switch worktrees from within the app
  - add new worktree (optionally from a branch)
  - remove and prune worktrees
  - lock/unlock worktrees with lock reason support
- feature: keybinding to open the current repo with a user-defined editor
- other: block bare git repos with clearer messaging on what is supported

### [v0.7.2]

- fix: fix pop up state not reset under the following condition:
  - after a successful git ops that require signing
  - suspend not configured

### [v0.7.1]

- fix: fix line overflow when rebase results in conflict with following condition:
  - commit signing enabled
  - suspend not configured

### [v0.7.0]

- feature: git blame — view line-by-line blame with commit info
- feature: interactive rebase
  - drop commit
  - reword commit
  - fixup/squash commit
- optimize: mouse interaction improvements
- optimize: rendering interaction improvements

### [v0.6.3]

- fix: rework v0.6.2 UI freeze fix with better handling to prevent UX degradation
- other: bump dep package version and utilize latest api

### [v0.6.2]

- fix: update commit log parsing seperator to prevent weird parse behaviour
- fix: fix UI freeze when git ops that require signing returns error

### [v0.6.1]

- fix: fix rebase incorrect git command flag and arguments for local branch rebase

### [v0.6.0]

- feature: reflog UI component with related functionality
- feature: rebase current branch onto any other branch (not limited to upstream)
- feature: create a local branch from a remote by selecting from the remote branch list (QOL)
- feature: merge branch with configurable fast-forward behavior via `--ff-merge` config option
- other: upgraded bubbletea, bubbles, and lipgloss dependencies from v2 pre-release to v2 stable

### [v0.5.0]

- optimize: revamp of instructions/keybindings popup
- feature: manual fetch all
- feature: remote management
- feature: revert commit
- feature: tag management
- feature: support commit and tag signing (GPG/SSH)

### [v0.4.1]

- hotfix: prevent deadlock in main thread by moving checking into goroutine when user navigate a list quickly which cause detail panel to constantly cancel and fetch relevant content

### [v0.4.0]

- feature: introduce copy and paste for input field
- feature: add config for max count retrieval for commit logs (`--max-commit-log-count`)
- feature: universal `--skip`
- feature: build commit-graph goroutine function so large repo benefit from it to speed up git log retrieval
- feature: add logging component panel and logging and log exporting feature
- feature: reposition line staging mode into line editing in general and allow line discard
- optimize: optimize branch,file,commit log and stash panel cursor reposition to retain selection

### [v0.3.1]

- fix: fix for cherry pick selection reinit after applying cherry pick git operation is executed

### [v0.3.0]

- fix: scrolling problem that will cause UI fix due to overscrolling by adding throttle for scrolling
- fix: unnecessary split when the files indexstate and worktree is both “?”
- fix: -/+ key conflict during typing mode by restricting -/+ key for left panel adjustments when in typing mode
- feature: introduce keybinding for universal `--continue` and universal `--abort` for git operation that accept this flag. e.g, cherry pick, merge etc
- feature: introduce individual line staging and unstaging
- feature: introduce cherry-pick

### [v0.2.1]

- Address a fix for CLRF (^M) that break detail view panel UI layout

### [v0.2.0]

- Added a new component to display a summary list of commits with a commit branching graph
- The details component now shows comprehensive information, including specific changes and diffs for each commit
- Implemented Hard, Soft, and Mixed reset functionality. New keybindings: `R` (reset latest commit) and `r` (reset selected commit)
- Added item counters to all popup lists for better visibility
- Introduced real-time adjustment of the left panel width using the `-` and `+` keys
- Added support for creating/pulling from remote branches and deleting local branches. New keybinding: `d` (delete local branch)
- Implemented a split view in the detail component for staged and unstaged changes. New keybindings: `[` and `]` (navigate between panels)
- Added an 'edit' feature to open specific files directly in the terminal or external IDE based on configuration. New keybinding: `e` (edit file)
- New feature to pull and create branch based of a remote branch

### [v0.1.3]

- hotfix: irrelevant git events trigger update and add control for git fetch

### [v0.1.2]

- hotfix: list counter not counting

### [v0.1.1]

- Context-based Process Management: Refactored Git operations to use context.Context for process cancellation and termination instead of manual process killing, providing cleaner and more reliable subprocess management
- Detail Panel Performance Optimization: Optimized the detail component panel info fetching to prevent UI blocking by implementing non-blocking async data retrieval, with additional optimizations to prevent unnecessary UI re-rendering
- Renamed/Copied File Handling: Added proper handling for renamed files (index state "R") in stage, unstage, and discard operations, and improved overall handling of copied and renamed files
- Git Stash Operations: Added output viewport and confirmation pop-ups for Git stash operations, with width adjustments for various TUI pop-ups
- Git Conflict Resolution: Introduced Git conflict detection and resolve options with enhanced thread-safety for streaming Git output to the UI. A new Keybinding for conflict resolution is added: `r` (resolve)
- Commit Output Control: Introduced InitialCommitStarted flag to control commit output viewport visibility and added viewport Y-offset adjustments for improved UI positioning

### [v0.1.0]

- Initial release in development
- Core TUI implementation
- Branch management and switching
- Interactive file staging
- Diff viewer
- Commit, pull and push operations
- Changes stash operation
- Multi-language support (en, ja, zh-hans, zh-hant)
- Real-time file system monitoring
- Configuration management
- Basic submodule support

## License

MIT License - see [LICENSE](LICENSE) file for details

## Acknowledgments

Built with:

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Terminal styling
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components

---

**Made with ❤️ for terminal enthusiasts who refuse to break their flow**
