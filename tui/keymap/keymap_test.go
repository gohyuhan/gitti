package keymap

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/gohyuhan/gitti/i18n"
)

func init() { i18n.InitGittiLanguageMapping("EN") }

func TestTheKeysOfTheFileAreReadAsBubbleTeaNamesThem(t *testing.T) {
	for text, want := range map[string]string{
		"p": "p", "P": "P", "shift+a": "A", "?": "?", "+": "+", "é": "é", "語": "語",
		"ctrl+p": "ctrl+p", "Ctrl+p": "ctrl+p", "shift+ctrl+a": "ctrl+shift+a", "alt+ctrl+x": "ctrl+alt+x", "ctrl++": "ctrl++", "ctrl+1": "ctrl+1",
		"Enter": "enter", "return": "enter", "escape": "esc", "shift+tab": "shift+tab", "ctrl+space": "ctrl+space", "PageUp": "pgup",
		"f5": "f5", "↑": "up", "ctrl+↑": "ctrl+up",
	} {
		if got, err := parseKey(text); err != nil || got != want {
			t.Errorf("%q is read as %q (%v), want %q", text, got, err, want)
		}
	}
	for _, text := range []string{"", " ", "g g", "ctrl+", "shift+1", "ctrl+A", "foo", "ctrl+foo", "f99", "\t", "ctrl+p "} {
		if got, err := parseKey(text); err == nil {
			t.Errorf("%q is read as %q, want an error", text, got)
		}
	}
}

func TestEveryDefaultKeyIsAKeyOfTheFileAndIsThereOnce(t *testing.T) {
	for _, group := range defaults {
		seen := map[string]Action{}
		for _, binding := range group.bindings {
			for _, key := range binding.keys {
				if name, err := parseKey(key); err != nil || name != key {
					t.Errorf("%s, %q is read as %q (%v)", group.mode, key, name, err)
				}
				if other := seen[key]; other != "" {
					t.Errorf("%s: %q runs %q and %q", group.mode, key, other, binding.action)
				}
				if slices.Contains(typingModes, group.mode) && IsPrintable(key) {
					t.Errorf("%s: %q types a character", group.mode, key)
				}
				seen[key] = binding.action
			}
		}
	}
	if problems := Default.lostExits(); len(problems) > 0 {
		t.Errorf("the default keys have problems: %q", problems)
	}
	if warnings := Default.warnings(); len(warnings) > 0 {
		t.Errorf("the default keys have warnings: %q", warnings)
	}
}

func inModes(modes string) []byte { return []byte(`{"version": 1, "modes": {` + modes + `}}`) }

func TestTheKeysOfTheUserWin(t *testing.T) {
	keys := parseFile(inModes(`"everywhere": {"ctrl+p": "push", "p": "none", "x": "pull"}, "branches": {"d": "fetch", "P": "none"}`))
	if len(keys.Problems) > 0 {
		t.Fatal(keys.Problems)
	}
	for _, test := range []struct {
		mode Mode
		key  string
		want Action
	}{
		{EverywhereMode, "ctrl+p", Push}, {EverywhereMode, "p", ""}, {EverywhereMode, "x", Pull}, {EverywhereMode, "P", Pull},
		{BranchesMode, "d", Fetch}, {BranchesMode, "n", NewBranch}, {StashesMode, "d", DropStash},
	} {
		if got := keys.Action(test.mode, test.key); got != test.want {
			t.Errorf("%s, %q runs %q, want %q", test.mode, test.key, got, test.want)
		}
	}
	if got := keys.Keys(EverywhereMode, Pull); !slices.Equal(got, []string{"x", "P"}) {
		t.Errorf("the keys of pull are %q, want the user's first", got)
	}
	if got := keys.Keys(BranchesMode, DeleteBranch); len(got) > 0 {
		t.Errorf("delete-branch still has the keys %q", got)
	}
	if got := keys.Fill("{push} {move-up/move-down} {delete-branch} {none of it}", "-"); got != "ctrl+p ↑/↓ - {none of it}" {
		t.Errorf("the text is %q", got)
	}
	keys = parseFile(inModes(`"everywhere": {"p": "none"}, "files": {"ctrl+o": "push"}, "stashes": {"x": "push"}`))
	if got := keys.Fill("{push} {fetch}", "-"); got != "ctrl+o (files), x (stashes) ctrl+f" {
		t.Errorf("the text of a key that only works in some panels is %q", got)
	}
	if got := keys.KeyOf(Push); got != "" {
		t.Errorf("push has the key %q in every panel", got)
	}
	if Default.Action(EverywhereMode, "p") != Push {
		t.Error("the user's keys changed the default ones")
	}
}

func TestAFileWithAProblemIsNotUsed(t *testing.T) {
	for name, test := range map[string]struct{ data, want string }{
		"no JSON":              {"{\n\"version\": 1,\n oops}", "line 3"},
		"unknown field":        {`{"version": 1, "mode": {}}`, "mode"},
		"no version":           {`{"modes": {}}`, "version"},
		"newer version":        {`{"version": 2, "modes": {}}`, "version"},
		"wrong type":           {"{\"version\": 1,\n\"modes\": {\"files\": {\"x\": 1}}}", "line 2"},
		"same key twice":       {string(inModes(`"files": {"x": "edit-file", "x": "stash-all"}`)), "duplicate"},
		"same key, two names":  {string(inModes(`"files": {"escape": "edit-file", "esc": "stash-all"}`)), "same key"},
		"unknown mode":         {string(inModes(`"file": {}`)), `"file" is not a mode`},
		"unknown key":          {string(inModes(`"files": {"foo": "edit-file"}`)), "unknown key"},
		"sequence":             {string(inModes(`"files": {"g g": "edit-file"}`)), "sequence"},
		"unknown action":       {string(inModes(`"files": {"x": "edit"}`)), `"edit" is not an action`},
		"action of other mode": {string(inModes(`"files": {"x": "delete-branch"}`)), `"delete-branch" does not work in this mode, it belongs to branches`},
		"force quit":           {string(inModes(`"files": {"ctrl+c": "none"}`)), "always quits"},
		"types a character":    {string(inModes(`"form": {"x": "submit"}`)), "types a character"},
		"no way to confirm":    {string(inModes(`"popup": {"enter": "none", "x": "confirm"}`)), `popup: "confirm" needs a key`},
		"no way to close":      {string(inModes(`"popup": {"esc": "none"}`)), `popup: "close" needs a key`},
		"close taken by form":  {string(inModes(`"form": {"esc": "submit"}`)), `"close" needs a key that types no character, you would get stuck without it (form uses its key first)`},
		"close taken by text":  {string(inModes(`"text": {"esc": "start-search"}`)), `"close" needs a key, you would get stuck without it (text uses its key first)`},
		"no way to submit":     {string(inModes(`"form": {"ctrl+e": "none"}`)), `"submit"`},
		"no way out of query":  {string(inModes(`"query": {"esc": "keep-query"}`)), `"cancel-query"`},
		"no end of the search": {string(inModes(`"search-results": {"esc": "next-match"}`)), `"end-search"`},
		"no end of editing":    {string(inModes(`"line-editing": {"esc": "none"}`)), `"leave-line-editing"`},
	} {
		keys := parseFile([]byte(test.data))
		if problems := strings.Join(keys.Problems, "\n"); !strings.Contains(problems, test.want) {
			t.Errorf("%s: the problems are %q, want %q", name, problems, test.want)
		}
		if keys.Action(FilesMode, "x") != "" || keys.Action(EverywhereMode, "p") != Push {
			t.Errorf("%s: the default keys are not used", name)
		}
	}
}

func TestFilesThatAreFine(t *testing.T) {
	for name, data := range map[string]string{
		"empty": "", "blank": " \n", "no modes": `{"version": 1}`, "mark at the start": "\xef\xbb\xbf" + string(inModes("")),
		"moved exits":     string(inModes(`"popup": {"esc": "none", "ctrl+q": "close", "enter": "none", "ctrl+o": "confirm"}`)),
		"printable extra": string(inModes(`"popup": {"x": "close"}`)),
	} {
		if keys := parseFile([]byte(data)); len(keys.Problems) > 0 {
			t.Errorf("%s: %q", name, keys.Problems)
		}
	}
}

func TestTheWarningsNameEveryClash(t *testing.T) {
	for name, test := range map[string]struct {
		modes string
		want  []string
	}{
		"nothing":                 {`"everywhere": {"ctrl+o": "push", "p": "none"}`, nil},
		"removed on purpose":      {`"files": {"s": "none"}`, nil},
		"stolen in the same mode": {`"files": {"s": "discard-file"}`, []string{`files: "stash-file" has no key any more`}},
		"swapped":                 {`"files": {"s": "stash-all", "S": "stash-file"}`, nil},
		"used by some panels":     {`"everywhere": {"o": "push"}`, []string{`everywhere, "o": the key does something else in worktrees`}},
		"used by every list":      {`"navigation": {"q": "move-down"}`, []string{`navigation, "q": the key does something else in everywhere`}},
		"never runs":              {`"details": {"/": "leave-details"}`, []string{`details, "/": "leave-details" never runs, because text uses the key first`}},
		"paste comes first":       {`"navigation": {"ctrl+p": "move-up"}`, []string{`navigation, "ctrl+p": the key does something else in input, cherry-pick, tags, worktrees, commits, reflog`}},
		"hides a panel key":       {`"files": {"p": "stash-all"}`, []string{`files, "p": this hides "push", which has no other key there`}},
		"hidden with another key": {`"everywhere": {"ctrl+o": "push"}, "files": {"p": "stash-all"}`, nil},
		"hidden with a panel key": {`"files": {"p": "stash-all", "ctrl+o": "push"}`, nil},
		"moves while marking":     {`"text": {"up": "start-search"}`, []string{`text, "up": the key does something else in marking`}},
		"copies while marking":    {`"details": {"y": "leave-details"}`, []string{`details, "y": the key does something else in marking`, `details, "y": this hides "copy"`}},
		"asks and confirms":       {`"files": {"enter": "discard-file"}`, []string{`files, "enter": the key also confirms, so pressing it twice runs "discard-file" before you can read the question`, `files: "open-file" has no key any more`}},
		"confirm on a git key":    {`"popup": {"d": "confirm"}`, []string{`branches, "d": the key also confirms`, `stashes, "d": the key also confirms`, `cherry-pick`}},
		"same byte":               {`"everywhere": {"ctrl+i": "push"}`, []string{`everywhere, "ctrl+i": many terminals send "tab" for this key`}},
		"rare keys":               {`"everywhere": {"ctrl+shift+x": "push", "ctrl+1": "pull", "shift+enter": "fetch", "super+x": "zoom", "ctrl+tab": "help"}`, []string{"ctrl+shift+x", "ctrl+1", "shift+enter", "super+x", "ctrl+tab"}},
		"common keys":             {`"everywhere": {"alt+x": "push", "ctrl+x": "pull", "f5": "fetch", "ctrl+up": "zoom", "alt+shift+x": "help", "ctrl+space": "blame", "ctrl++": "none"}`, nil},
	} {
		keys := parseFile(inModes(test.modes))
		if len(keys.Problems) > 0 {
			t.Errorf("%s: %q", name, keys.Problems)
		}
		all := strings.Join(keys.Warnings, "\n")
		for _, want := range test.want {
			if !strings.Contains(all, want) {
				t.Errorf("%s: the warnings are\n%s\nwant %s", name, all, want)
			}
		}
		if (len(test.want) == 0) != (all == "") || name != "confirm on a git key" && len(keys.Warnings) != len(test.want) {
			t.Errorf("%s: the warnings are\n%s\nwant %d", name, all, len(test.want))
		}
	}
}

// KEYBINDING.md lists every action with its default keys, and its examples are files without problems.
func TestTheGuideMatchesTheKeys(t *testing.T) {
	data, err := os.ReadFile("../../KEYBINDING.md")
	if err != nil {
		t.Fatal(err)
	}
	guide := strings.ReplaceAll(string(data), "\r\n", "\n")
	_, tables, _ := strings.Cut(guide, "\n## Modes and actions\n")
	tables, _, _ = strings.Cut(tables, "\n## ")
	var got, want []string
	for line := range strings.Lines(tables) {
		if cells := strings.Split(line, "|"); strings.HasPrefix(line, "### ") {
			got = append(got, strings.TrimSpace(line))
		} else if strings.HasPrefix(line, "| `") {
			got = append(got, strings.TrimSpace(cells[1])+" "+strings.TrimSpace(cells[2]))
		}
	}
	for _, group := range defaults {
		want = append(want, "### `"+string(group.mode)+"`")
		for _, binding := range group.bindings {
			want = append(want, "`"+string(binding.action)+"` `"+strings.Join(binding.keys, "`, `")+"`")
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("the guide lists\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	examples := strings.Split(guide, "```json\n")[1:]
	for _, example := range examples {
		example, _, _ = strings.Cut(example, "```")
		if keys := parseFile([]byte(example)); keys == Default || len(keys.Problems)+len(keys.Warnings) > 0 {
			t.Errorf("the example\n%s\nhas the problems %q and the warnings %q", example, keys.Problems, keys.Warnings)
		}
	}
	if len(examples) == 0 {
		t.Error("the guide has no example")
	}
}
