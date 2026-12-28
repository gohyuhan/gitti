package cmd

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gohyuhan/gitti/constant"
	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/keymap"
)

type result struct {
	code           int
	stdout, stderr string
	openedTui      bool
}

// newHome gives gitti its own home folder with default settings.
func newHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	for _, name := range []string{"HOME", "USERPROFILE", "XDG_CONFIG_HOME", "APPDATA", "AppData"} {
		t.Setenv(name, home)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, "gitconfig"))
	reload(t)
	executor.InitCmdExecutor(home)
	return home
}

func reload(t *testing.T) {
	t.Helper()
	if err := settings.InitOrReadConfig(); err != nil {
		t.Fatal(err)
	}
	i18n.InitGittiLanguageMapping("en")
}

func gitti(t *testing.T, home string, args ...string) result {
	t.Helper()
	var got result
	got.stdout = capture(t, &os.Stdout, func() {
		got.stderr = capture(t, &os.Stderr, func() {
			got.code = Execute(home, args, func() { got.openedTui = true })
		})
	})
	return got
}

func capture(t *testing.T, file **os.File, run func()) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "output")
	output, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	original := *file
	*file = output
	defer func() { *file = original }()
	run()
	if _, err := output.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	text, err := io.ReadAll(output)
	if err != nil {
		t.Fatal(err)
	}
	output.Close()
	return string(text)
}

func TestNoFlagOpensTheTui(t *testing.T) {
	home := newHome(t)
	for _, args := range [][]string{nil, {"--update=false"}, {"--editor=false"}} {
		if got := gitti(t, home, args...); !got.openedTui || got.code != 0 || got.stdout+got.stderr != "" {
			t.Errorf("gitti %v: %+v", args, got)
		}
	}
}

func TestVersion(t *testing.T) {
	home := newHome(t)
	for _, arg := range []string{"--version", "-version"} {
		if got := gitti(t, home, arg); got.code != 0 || got.stdout != constant.APPVERSION+"\n" || got.openedTui {
			t.Errorf("gitti %s: %+v", arg, got)
		}
	}
}

func TestEachSettingFlagIsSaved(t *testing.T) {
	home := newHome(t)
	config := func() settings.GittiConfigSettings { return *settings.GITTICONFIGSETTINGS }
	for _, test := range []struct {
		args  []string
		saved func() bool
	}{
		{[]string{"--language", "ja"}, func() bool { return strings.EqualFold(config().LanguageCode, "ja") }},
		{[]string{"--language=zh-hans"}, func() bool { return strings.EqualFold(config().LanguageCode, "zh-hans") }},
		{[]string{"-language", "en"}, func() bool { return strings.EqualFold(config().LanguageCode, "en") }},
		{[]string{"-init-dbranch=trunk"}, func() bool { return config().GitInitDefaultBranch == "trunk" }},
		{[]string{"--auto-update", "false"}, func() bool { return !config().AutoUpdate }},
		{[]string{"--auto-update", "TRUE"}, func() bool { return config().AutoUpdate }},
		{[]string{"--max-commit-log-count", "123"}, func() bool { return config().MaxCommitLogCount == 123 }},
		{[]string{"--max-reflog-count", "456"}, func() bool { return config().MaxRefLogCount == 456 }},
		{[]string{"--allow-commit-graph-write", "false"}, func() bool { return !config().AllowCommitGraphWrite }},
		{[]string{"--max-log-count", "77"}, func() bool { return config().MaxLogCount == 77 }},
		{[]string{"--show-x-log", "5"}, func() bool { return config().ShowXLog == 5 }},
		{[]string{"--override-signing-ui-suspend", "true"}, func() bool { return config().OverrideSigningUISuspend }},
		{[]string{"--ff-merge", "true"}, func() bool { return config().FfMerge }},
	} {
		got := gitti(t, home, test.args...)
		if got.code != 0 || got.stdout == "" || got.stderr != "" || got.openedTui {
			t.Errorf("gitti %v: %+v", test.args, got)
		}
		reload(t)
		if !test.saved() {
			t.Errorf("gitti %v did not save the setting", test.args)
		}
	}
}

func TestGlobalAlsoSetsTheBranchOfGit(t *testing.T) {
	home := newHome(t)
	if got := gitti(t, home, "--init-dbranch", "trunk", "--global"); got.code != 0 {
		t.Fatalf("%+v", got)
	}
	branch, err := exec.Command("git", "config", "--global", "init.defaultBranch").Output()
	if err != nil || strings.TrimSpace(string(branch)) != "trunk" || settings.GITTICONFIGSETTINGS.GitInitDefaultBranch != "trunk" {
		t.Fatalf("git has %q (%v), gitti has %q", branch, err, settings.GITTICONFIGSETTINGS.GitInitDefaultBranch)
	}
}

func TestInvalidInputChangesNothing(t *testing.T) {
	home := newHome(t)
	for _, test := range []struct {
		args []string
		code int
		says string
	}{
		{[]string{"--language", "xx"}, 1, "[xx] is not supported"},
		{[]string{"--language", ""}, 1, "--language needs a value"},
		{[]string{"--init-dbranch="}, 1, "--init-dbranch needs a value"},
		{[]string{"--auto-update", "maybe"}, 1, "`true`"},
		{[]string{"--ff-merge", "1"}, 1, "true"},
		{[]string{"--max-commit-log-count", "0"}, 1, "less than 10"},
		{[]string{"--max-reflog-count", "9"}, 1, "less than 10"},
		{[]string{"--max-log-count", "2"}, 1, "less than 3 (ShowXLog is 3)"},
		{[]string{"--show-x-log", "301"}, 1, "larger than 300 (MaxLogCount is 300)"},
		{[]string{"--show-x-log", "0"}, 1, "at least 1"},
		{[]string{"--show-x-log=-4"}, 1, "at least 1"},
		{[]string{"--max-log-count", "many"}, 2, "many"},
		{[]string{"--language"}, 2, "needs an argument"},
		{[]string{"--unknown"}, 2, "unknown flag: --unknown"},
		{[]string{"-unknown"}, 2, "unknown"},
		{[]string{"status"}, 2, `unknown command "status"`},
		{[]string{"--global"}, 2, "--init-dbranch"},
		{[]string{"--language", "ja", "--ff-merge", "true"}, 2, "--language, --ff-merge"},
		{[]string{"--update", "--editor"}, 2, "--update, --editor"},
	} {
		before := *settings.GITTICONFIGSETTINGS
		got := gitti(t, home, test.args...)
		if got.code != test.code || got.stdout != "" || !strings.Contains(got.stderr, test.says) || got.openedTui {
			t.Errorf("gitti %v: %+v, want code %d and %q", test.args, got, test.code, test.says)
		}
		reload(t)
		if !reflect.DeepEqual(*settings.GITTICONFIGSETTINGS, before) {
			t.Errorf("gitti %v changed the settings", test.args)
		}
	}
}

func TestHelpListsEveryFlagInEveryLanguage(t *testing.T) {
	home := newHome(t)
	for _, language := range i18n.SUPPORTED_LANGUAGE_CODE {
		i18n.InitGittiLanguageMapping(language)
		got := gitti(t, home, "--help")
		if got.code != 0 || got.openedTui || !strings.HasPrefix(got.stdout, i18n.LANGUAGEMAPPING.CommandDescription) {
			t.Fatalf("%s: %+v", language, got)
		}
		if strings.Contains(got.stdout, "[=") {
			t.Errorf("%s: the help shows the values of switches:\n%s", language, got.stdout)
		}
		for _, name := range []string{"version", "language string", "init-dbranch string", "global", "auto-update string", "update", "editor",
			"max-commit-log-count int", "max-reflog-count int", "allow-commit-graph-write string", "max-log-count int", "show-x-log int", "keys", "doctor",
			"override-signing-ui-suspend string", "ff-merge string"} {
			if !strings.Contains(got.stdout, "--"+name+" ") {
				t.Errorf("%s: the help does not list --%s", language, name)
			}
		}
	}
}

func TestKeysListsTheKeysAndTheProblemsOfTheFile(t *testing.T) {
	home := newHome(t)
	path := filepath.Join(home, keymap.FileName)
	t.Cleanup(func() { keymap.Current = keymap.Default })
	for _, test := range []struct {
		file   string
		code   int
		row    string
		stderr string
	}{
		{`{"version": 1, "modes": {"everywhere": {"ctrl+p": "push"}}}`, 0, "everywhere ctrl+p push user", ""},
		{`{"version": 1, "modes": {"everywhere": {"ctrl+p": "explode"}}}`, 1, "everywhere p push default", "explode"},
	} {
		if err := os.WriteFile(path, []byte(test.file), 0o644); err != nil {
			t.Fatal(err)
		}
		keymap.Load(path)
		got := gitti(t, home, "--keys")
		if got.code != test.code || !strings.Contains(got.stderr, test.stderr) || (got.stderr == "") != (test.stderr == "") || got.openedTui {
			t.Errorf("%s: code %d, stderr %q", test.file, got.code, got.stderr)
		}
		if !strings.Contains(strings.Join(strings.Fields(got.stdout), " "), test.row) {
			t.Errorf("%s: the list has no row %q:\n%s", test.file, test.row, got.stdout)
		}
	}
}

func TestDoctorChecksTheKeyFile(t *testing.T) {
	home := newHome(t)
	path, err := settings.ConfigFilePath(keymap.FileName)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { keymap.Current = keymap.Default })
	for _, test := range []struct {
		file string // "" for no file
		code int
		says []string
	}{
		{"", 0, []string{path, "[ok] the file does not exist"}},
		{`{"version": 1, "modes": {"everywhere": {"ctrl+o": "push"}}}`, 0, []string{path, "[ok] no problems"}},
		{`{"version": 1, "modes": {"everywhere": {"o": "push"}}}`, 0, []string{`[warn] everywhere, "o"`, "gitti uses the keys of the file"}},
		{`{"version": 1, "modes": {"everywhere": {"o": "explode"}, "popup": {"foo": "close"}}}`, 1, []string{`[fail] everywhere, "o"`, `[fail] popup, "foo"`}},
	} {
		if test.file != "" {
			if err := os.WriteFile(path, []byte(test.file), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		keymap.Load(path)
		got := gitti(t, home, "--doctor")
		if got.code != test.code || (got.stderr != "") != (test.code != 0) || got.openedTui {
			t.Errorf("%s: %+v, want code %d", test.file, got, test.code)
		}
		for _, want := range test.says {
			if !strings.Contains(got.stdout, want) {
				t.Errorf("%s: the report is\n%s\nwant %q", test.file, got.stdout, want)
			}
		}
	}
}

func TestAnimationsAreTurnedOffOneByOne(t *testing.T) {
	home := newHome(t)
	for _, step := range []struct {
		value string
		code  int
		says  string
		isOn  bool
		off   []string
	}{
		{"push=false", 0, "push is off", true, []string{"push"}},
		{"Commit=FALSE", 0, "commit is off", true, []string{"push", "commit"}},
		{"push=false", 0, "push is off", true, []string{"commit", "push"}},
		{"push=true", 0, "push is on", true, []string{"commit"}},
		{"false", 0, "Animations are off", false, []string{"commit"}},
		{"true", 0, "Animations are on", true, []string{"commit"}},
		{"rocket=false", 1, "force-push", true, []string{"commit"}},
		{"push=maybe", 1, "push=false", true, []string{"commit"}},
	} {
		got := gitti(t, home, "--animation", step.value)
		if got.code != step.code || !strings.Contains(got.stdout+got.stderr, step.says) {
			t.Errorf("--animation %s: %+v, want code %d and %q", step.value, got, step.code, step.says)
		}
		reload(t)
		if s := settings.GITTICONFIGSETTINGS; s.Animation != step.isOn || !reflect.DeepEqual(s.AnimationsOff, step.off) {
			t.Errorf("after --animation %s: %v, off %v", step.value, s.Animation, s.AnimationsOff)
		}
	}
}
