# Keybindings

You can put any gitti action on the key you want. Without a file, gitti uses the default keys.

- [Quick start](#quick-start)
- [The file](#the-file)
- [Examples](#examples)
- [Key names](#key-names)
- [Which key wins](#which-key-wins)
- [Check the file](#check-the-file)
- [Modes and actions](#modes-and-actions)
- [Steps for an AI agent](#steps-for-an-ai-agent)

## Quick start

1. Run `gitti --doctor`. Its first line is the path of the file.
2. Create the file at that path:

   ```json
   {
     "version": 1,
     "modes": {
       "everywhere": { "ctrl+o": "push" }
     }
   }
   ```

3. Run `gitti --doctor` again. It checks the file.
4. Start gitti again. `ctrl+o` now pushes, and `p` still does too.

## The file

The file is `keybinding.json` in the configuration folder of gitti:

| System | Path |
| --- | --- |
| macOS | `~/Library/Application Support/gitti/keybinding.json` |
| Linux | `~/.config/gitti/keybinding.json`, or `$XDG_CONFIG_HOME/gitti/keybinding.json` if that variable is set |
| Windows | `%APPDATA%\gitti\keybinding.json` |

Its content has two fields:

- `version` is always `1`. It is required.
- `modes` holds the keys of each mode, written as `"key": "action"`. A **mode** is where a key works: a panel, a kind of popup or a state. An **action** is what gitti does.

These rules apply:

- The file changes only the keys that it names. All other default keys stay.
- To add a key, name it. The old key of the action also stays.
- To move an action, name the new key and set the old key to `"none"`.
- To remove a key, set it to `"none"`.
- One key does one thing in a mode. The same key twice in a mode is a mistake.
- An action works only in its own mode. One exception: the modes of the panels, from `branches` to `line-editing` in the [list](#modes-and-actions), also accept the actions of `everywhere`.
- The file is plain JSON, so it has no comments and no comma after the last entry.
- gitti reads the file only when it starts, and never changes it.

The hint line, the panel titles and the help (`?`) always show your keys.

## Examples

Move push from `p` to `ctrl+o`:

```json
{ "version": 1, "modes": { "everywhere": { "ctrl+o": "push", "p": "none" } } }
```

Close popups with `ctrl+q` too:

```json
{ "version": 1, "modes": { "popup": { "ctrl+q": "close" } } }
```

Swap two keys in the files panel:

```json
{ "version": 1, "modes": { "files": { "s": "stash-all", "S": "stash-file" } } }
```

Fetch with `f`, but only in the list of branches:

```json
{ "version": 1, "modes": { "branches": { "f": "fetch" } } }
```

Turn off the two keys that open a browser:

```json
{ "version": 1, "modes": { "everywhere": { "ctrl+g": "none", "ctrl+l": "none" } } }
```

Change several modes at once:

```json
{
  "version": 1,
  "modes": {
    "everywhere": { "f5": "fetch", "ctrl+f": "none" },
    "files": { "x": "discard-file", "d": "none" },
    "form": { "ctrl+s": "submit" }
  }
}
```

## Key names

| Kind | How to write it |
| --- | --- |
| A character | The character: `x`, `?`, `+`, `1` |
| An uppercase letter | `X` or `shift+x` |
| Another character that needs shift | The character itself: `!`, not `shift+1` |
| Named keys | `enter` (or `return`), `esc` (or `escape`), `space`, `tab`, `backspace`, `insert`, `delete`, `home`, `end`, `pgup` (or `pageup`), `pgdown` (or `pagedown`), `f1` to `f12` |
| Arrows | `up`, `down`, `left`, `right`, or `↑`, `↓`, `←`, `→` |
| With modifiers | `ctrl+x`, `alt+x`, `shift+tab`, `ctrl+alt+x`, `ctrl+up` |

- The modifiers are `ctrl`, `alt`, `shift`, `meta`, `hyper` and `super`. Their order does not matter.
- Uppercase and lowercase count only for a single letter: `x` and `X` are two keys, but `Enter` is `enter`.
- With `ctrl` or `alt`, write a lowercase letter: `alt+shift+x`, not `alt+X`.
- A sequence of keys such as `g g` is not supported.
- `ctrl+c` always quits gitti. You cannot change it.

Your terminal decides which keys it can send:

- Many terminals send `ctrl+i` as `tab`, `ctrl+m` as `enter` and `ctrl+[` as `esc`.
- Many terminals cannot send `ctrl` with `shift` and a character, `ctrl` with a digit or most punctuation, `ctrl+enter`, `shift+enter`, `ctrl+tab`, or keys with `super`, `meta` or `hyper`.
- For `alt` keys in the macOS Terminal, turn on "Use Option as Meta key" in the keyboard settings of the profile.

## Which key wins

Several modes can be active together. gitti asks them in this order, and the first one that can use the key gets it:

1. `marking` and `navigation`, while you mark lines
2. `search-results`, while a text has a search
3. `text`, while a text has the focus
4. The open popup: `merge`, `cherry-pick` or `rebase`, then `popup`. Without a popup, the focused panel. For the details that is `line-editing`, then `details`, then the list they belong to.
5. `everywhere`
6. `navigation`

For example, `d` in `files` wins over `d` in `everywhere`.

While you type, the order is different:

- In a search or a filter, only `query` is active.
- In an input of a popup, the order is `form`, `popup`, `input`, `navigation`.
- A key that types a character always types it. So `"popup": { "q": "close" }` closes a popup only while no input has the focus. `input`, `query` and `form` accept no such keys at all.

Some actions do not work in every place where their mode is active:

- In a popup, only these actions of `everywhere` work, and only while you do not type: `stage-all`, `unstage-all`, `open-author-github`, `open-author-linkedin`.
- In the details, only these actions of the list work: `fetch-tags`, `push-tag`, `cherry-pick`, `cherry-pick-reflog-entry`, `prune-worktrees`.
- While you type in the filter of a popup, only `move-up`, `move-down`, `page-up` and `page-down` move its list. In other inputs, no `navigation` key works.

The mouse does not depend on your keys. A double click always does what `enter` does by default, or `space` in a list where you select several rows.

## Check the file

```bash
gitti --doctor  # Check the file for problems and clashes
gitti --keys    # List every mode, key and action, and if a key is a default or yours
```

### `[fail]`: gitti does not use the file

One mistake is enough: gitti then uses only the default keys, and shows the mistakes when it starts. `gitti --doctor` ends with exit code 1.

| Message | What to do |
| --- | --- |
| `line 3: …` | Fix the JSON at that line. A comma after the last entry, a repeated key and an unknown field are common causes. |
| `"version" must be 1` | Add `"version": 1`. |
| `… is not a mode`, `… is not an action` | Take a name from [the list](#modes-and-actions). |
| `… does not work in this mode, it belongs to …` | Move the entry to the mode that the message names. |
| `another entry is the same key` | Remove one of the two, e.g. `esc` and `escape`. |
| `this key always quits gitti` | Use another key than `ctrl+c`. |
| `this key types a character here` | Use a key with `ctrl` or `alt`. |
| `unknown key`, `a sequence of keys is not supported`, `write …` | See [Key names](#key-names). |
| `… needs a key, you would get stuck without it` | Give the action a key that no mode before it uses. |

These actions must always keep a key that works, so that you never get stuck: `confirm` and `close` in `popup`, `submit` in `form`, `keep-query` and `cancel-query` in `query`, `end-search` in `search-results`, and `leave-line-editing` in `line-editing`. In `popup`, `form` and `query`, one of the keys must type no character.

### `[warn]`: gitti uses the file, but a key may surprise you

The exit code is 0. You can keep the file as it is.

| Message | What it means |
| --- | --- |
| `the key does something else in …` | The modes in the message use the key first. Your action runs only elsewhere. |
| `… never runs, because … uses the key first` | Your key has no effect. Choose another key. |
| `this hides …, which has no other key there` | An action of a later mode cannot be reached while your mode is active. |
| `… has no key any more` | You gave the only key of an action to another one. |
| `the key also confirms, so pressing it twice runs …` | The same key opens a question about losing work and answers it with yes. |
| `many terminals send … for this key`, `many terminals cannot send this key` | The key may not work in your terminal. See [Key names](#key-names). |

## Modes and actions

### `everywhere`

Every panel. A key of the focused panel wins over a key here.

| Action | Default keys | What it does |
| --- | --- | --- |
| `focus-branches` | `1` | Go to the panel with branches, tags, remotes and worktrees |
| `focus-files` | `2` | Go to the modified files |
| `focus-commits` | `3` | Go to the commit log and the reflog |
| `focus-stashes` | `4` | Go to the stashes |
| `focus-log` | `/` | Go to the log |
| `next-panel` | `tab` | Go to the next panel |
| `previous-panel` | `shift+tab` | Go to the previous panel |
| `previous-list` | `<` | Show the previous list of the panel, e.g. from tags to branches |
| `next-list` | `>` | Show the next list of the panel, e.g. from branches to tags |
| `zoom` | `z` | Show only the focused panel, or all panels again |
| `narrow-left-panels` | `-` | Make the left panels narrower |
| `widen-left-panels` | `+` | Make the left panels wider |
| `filter` | `F` | Filter the focused list |
| `edit-lines` | `L` | Start line editing in the details of a modified file |
| `copy` | `y` | Copy a value of the selected row |
| `commit` | `c` | Commit the staged changes |
| `amend-commit` | `A` | Change the latest commit |
| `blame` | `b` | Open git blame |
| `push` | `p` | Push |
| `pull` | `P` | Pull |
| `fetch` | `ctrl+f` | Fetch |
| `stage-all` | `ctrl+s` | Stage all changes |
| `unstage-all` | `ctrl+u` | Unstage all changes |
| `continue-operation` | `C` | Continue a paused merge, rebase, cherry-pick or revert |
| `abort-operation` | `ctrl+a` | Abort a paused operation |
| `skip-operation` | `ctrl+k` | Skip the current commit of a paused operation |
| `help` | `?` | Open the help |
| `open-repository` | `O` | Open the repository in your editor |
| `open-author-github` | `ctrl+g` | Open the GitHub page of the author |
| `open-author-linkedin` | `ctrl+l` | Open the LinkedIn page of the author |
| `quit` | `q`, `Q` | Quit gitti |

### `branches`

The list of local branches.

| Action | Default keys | What it does |
| --- | --- | --- |
| `switch-branch` | `enter` | Switch to the branch |
| `new-branch` | `n` | Create a branch |
| `rename-branch` | `e` | Rename the branch (local only) |
| `delete-branch` | `d` | Delete the branch |
| `merge-branches` | `m` | Merge branches into the current one |
| `rebase-branch` | `r` | Rebase the current branch |

### `tags`

The list of tags.

| Action | Default keys | What it does |
| --- | --- | --- |
| `open-tag-actions` | `enter` | Switch to the tag, or create a branch from it |
| `new-branch-from-tag` | `n` | Create a branch from the tag |
| `delete-tag` | `d` | Delete the tag |
| `fetch-tags` | `f` | Fetch tags |
| `push-tag` | `ctrl+p` | Push tags |

### `remotes`

The list of remotes.

| Action | Default keys | What it does |
| --- | --- | --- |
| `track-remote` | `enter` | Use the remote as the tracking upstream |
| `add-remote` | `n` | Add a remote |
| `edit-remote` | `e` | Edit the remote |
| `remove-remote` | `d` | Remove the remote |

### `worktrees`

The list of worktrees.

| Action | Default keys | What it does |
| --- | --- | --- |
| `switch-worktree` | `enter` | Switch to the worktree |
| `add-worktree` | `n` | Add a worktree |
| `lock-worktree` | `o` | Lock or unlock the worktree |
| `remove-worktree` | `backspace` | Remove the worktree |
| `prune-worktrees` | `ctrl+p` | Prune stale worktrees |

### `files`

The list of modified files.

| Action | Default keys | What it does |
| --- | --- | --- |
| `open-file` | `enter` | Show the changes of the file |
| `stage-file` | `space` | Stage or unstage the file |
| `discard-file` | `d` | Discard the changes of the file |
| `edit-file` | `e` | Open the file in your editor |
| `ignore-file` | `i` | Add the untracked file to `.gitignore` |
| `resolve-conflict` | `r` | Resolve the conflict of the file |
| `stash-file` | `s` | Stash the file |
| `stash-all` | `S` | Stash all files |

### `commits`

The commit log.

| Action | Default keys | What it does |
| --- | --- | --- |
| `open-commit-files` | `enter` | Show the files of the commit |
| `open-commit` | `space` | Focus the details of the commit |
| `interactive-rebase` | `i` | Squash, reword or drop commits |
| `reset-to-commit` | `r` | Reset to the commit |
| `reset-latest-commit` | `R` | Reset the latest commit |
| `create-tag` | `t` | Create a tag on the commit |
| `revert-commit` | `ctrl+r` | Revert the commit |
| `cherry-pick` | `ctrl+p` | Start a cherry-pick |

### `reflog`

The reflog.

| Action | Default keys | What it does |
| --- | --- | --- |
| `open-reflog-entry` | `enter` | Show the entry |
| `interactive-rebase` | `i` | Squash, reword or drop commits |
| `new-branch-from-reflog` | `n` | Create a branch from the entry |
| `reset-to-reflog-entry` | `r` | Reset to the entry |
| `cherry-pick-reflog-entry` | `ctrl+p` | Cherry-pick the entry |

### `commit-files`

The files of a commit.

| Action | Default keys | What it does |
| --- | --- | --- |
| `open-commit-file` | `enter` | Show the changes of the file |
| `checkout-commit-file` | `c` | Take the file as it is in the commit |
| `discard-commit-file` | `d` | Take the file as it was before the commit |
| `leave-commit-files` | `esc` | Go back to the commit log |

### `stashes`

The list of stashes.

| Action | Default keys | What it does |
| --- | --- | --- |
| `open-stash` | `enter` | Show the stash |
| `apply-stash` | `space` | Apply the stash and keep it |
| `pop-stash` | `backspace` | Apply the stash and remove it |
| `drop-stash` | `d` | Delete the stash |

### `log`

The log of gitti.

| Action | Default keys | What it does |
| --- | --- | --- |
| `open-log` | `enter` | Focus the text of the log |
| `export-log` | `e` | Save the log to a file |
| `leave-log` | `esc` | Go back |

### `details`

The text on the right side.

| Action | Default keys | What it does |
| --- | --- | --- |
| `leave-details` | `esc` | Go back to the list |
| `show-first-details` | `[` | Go to the first text, e.g. the staged changes |
| `show-second-details` | `]` | Go to the second text, e.g. the unstaged changes |

### `line-editing`

The details while you edit single lines.

| Action | Default keys | What it does |
| --- | --- | --- |
| `stage-line` | `space` | Stage or unstage the line |
| `discard-line` | `d` | Discard the line |
| `leave-line-editing` | `esc` | End line editing |

### `navigation`

Every list and every text, also in popups.

| Action | Default keys | What it does |
| --- | --- | --- |
| `move-up` | `up`, `k` | Move up |
| `move-down` | `down`, `j` | Move down |
| `page-up` | `pgup` | Move up by a page |
| `page-down` | `pgdown` | Move down by a page |
| `go-to-start` | `home`, `g` | Go to the start |
| `go-to-end` | `end`, `G` | Go to the end |
| `scroll-left` | `left`, `h` | Scroll left |
| `scroll-right` | `right`, `l` | Scroll right |

### `text`

A focused text: the details, the log, or a text in a popup.

| Action | Default keys | What it does |
| --- | --- | --- |
| `start-search` | `/` | Start a search |
| `start-marking` | `v` | Start to mark lines |

### `search-results`

A text that has a search.

| Action | Default keys | What it does |
| --- | --- | --- |
| `next-match` | `n` | Go to the next match |
| `previous-match` | `N` | Go to the previous match |
| `end-search` | `esc` | End the search |

### `marking`

While you mark lines. Any other key ends the marking, then does its normal job.

| Action | Default keys | What it does |
| --- | --- | --- |
| `copy-marked` | `y` | Copy the marked lines |
| `end-marking` | `esc`, `v` | End the marking |

### `input`

An input field of a popup.

| Action | Default keys | What it does |
| --- | --- | --- |
| `next-input` | `tab` | Go to the next input |
| `previous-input` | `shift+tab` | Go to the previous input |
| `paste` | `ctrl+p` | Paste the clipboard |
| `copy-input` | `ctrl+y` | Copy the text of the input |

### `query`

While you type a search or a filter.

| Action | Default keys | What it does |
| --- | --- | --- |
| `keep-query` | `enter` | Keep the search or the filter |
| `cancel-query` | `esc` | Cancel the search, or clear the filter |

### `popup`

Every popup.

| Action | Default keys | What it does |
| --- | --- | --- |
| `confirm` | `enter` | Confirm, or choose the selected row |
| `close` | `esc` | Cancel or close |

### `form`

Popups with a text of several lines, such as commit. There, `submit` takes the place of `confirm`.

| Action | Default keys | What it does |
| --- | --- | --- |
| `submit` | `ctrl+e` | Run with the text |

### `merge`

The popup that selects branches to merge.

| Action | Default keys | What it does |
| --- | --- | --- |
| `pick-branch` | `space` | Select or unselect the branch |
| `next-branch-list` | `tab` | Go to the next list |
| `previous-branch-list` | `shift+tab` | Go to the previous list |

### `cherry-pick`

The cherry-pick popups.

| Action | Default keys | What it does |
| --- | --- | --- |
| `pick-cherry-commit` | `space` | Select or unselect the commit |
| `edit-cherry-picks` | `e` | Edit the selected commits |
| `apply-cherry-picks` | `a` | Apply the selected commits |
| `choose-cherry-picks` | `ctrl+p` | Choose commits |
| `remove-cherry-pick` | `d` | Remove the commit from the selection |
| `clear-cherry-picks` | `backspace` | Clear the selection |

### `rebase`

The popups that select commits for an interactive rebase.

| Action | Default keys | What it does |
| --- | --- | --- |
| `pick-commit` | `space` | Select or unselect the commit |
| `show-commit-details` | `>` | Go to the preview |
| `show-commit-list` | `<` | Go to the list of commits |

## Steps for an AI agent

1. Run `gitti --doctor` and take the path of the file from the first line.
2. Read the file if it exists, and keep its entries. gitti rejects the same mode or key twice, so add to the mode that is there.
3. Find the mode and the action in [Modes and actions](#modes-and-actions), or in the output of `gitti --keys`. Never guess a name.
4. Ask the user if an added key should replace the old one. If yes, set the old key to `"none"`.
5. Write the file as plain JSON with `"version": 1`.
6. Run `gitti --doctor`. With exit code 1, fix every `[fail]` and run it again: some mistakes show only after the others are fixed.
7. Tell the user about every `[warn]`, and that gitti must be started again.
