package settings

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gohyuhan/gitti/constant"
)

// useTempConfig points the user config directory at a temp folder and writes content (if any)
// as gitti's config file. It returns the config file path.
func useTempConfig(t *testing.T, content string) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("AppData", home)
	dir, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, constant.APPNAME, "config.json")
	if content != "" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	previous := GITTICONFIGSETTINGS
	t.Cleanup(func() { GITTICONFIGSETTINGS = previous })
	return path
}

func readConfig(t *testing.T) {
	t.Helper()
	if err := InitOrReadConfig(); err != nil {
		t.Fatal(err)
	}
}

func update(t *testing.T, change func(*GittiConfigSettings)) {
	t.Helper()
	if err := Update(change); err != nil {
		t.Fatal(err)
	}
}

func TestASettingKeepsWhatAnotherGittiSaved(t *testing.T) {
	path := useTempConfig(t, "{}")
	readConfig(t)
	if err := os.WriteFile(path, []byte(`{"editor": "zed", "ff_merge": true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	update(t, func(s *GittiConfigSettings) { s.LanguageCode = "JA" })
	readConfig(t)
	if got := GITTICONFIGSETTINGS; got.Editor != "zed" || !got.FfMerge || got.LanguageCode != "JA" {
		t.Errorf("the settings are %+v", *got)
	}
}

func TestASettingThatCannotBeSavedIsReported(t *testing.T) {
	path := useTempConfig(t, "{}")
	readConfig(t)
	if err := os.WriteFile(path, []byte("{ broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Update(func(s *GittiConfigSettings) { s.LanguageCode = "JA" }); err == nil {
		t.Error("a broken file is not reported")
	}
	if after, _ := os.ReadFile(path); string(after) != "{ broken" {
		t.Errorf("the broken file was replaced by %s", after)
	}

	// a folder in place of the file cannot be replaced
	if err := errors.Join(os.Remove(path), os.MkdirAll(filepath.Join(path, "folder"), 0o755)); err != nil {
		t.Fatal(err)
	}
	if err := Update(func(s *GittiConfigSettings) { s.LanguageCode = "JA" }); err == nil {
		t.Error("a failed save is not reported")
	}
}

func TestDisabledOptionsStayDisabledAfterRestart(t *testing.T) {
	useTempConfig(t, "")
	readConfig(t)
	update(t, func(s *GittiConfigSettings) { s.AutoUpdate, s.AllowCommitGraphWrite = false, false })

	for restart := 0; restart < 2; restart++ {
		readConfig(t)
		if GITTICONFIGSETTINGS.AutoUpdate || GITTICONFIGSETTINGS.AllowCommitGraphWrite {
			t.Fatalf("disabled options came back after a restart: %+v", *GITTICONFIGSETTINGS)
		}
	}
}

func TestOptionsMissingFromTheFileGetTheirDefault(t *testing.T) {
	useTempConfig(t, `{"language_code": "JA", "auto_update": false}`)
	readConfig(t)
	if GITTICONFIGSETTINGS.LanguageCode != "JA" || GITTICONFIGSETTINGS.AutoUpdate {
		t.Fatalf("values of the file were not kept: %+v", *GITTICONFIGSETTINGS)
	}
	if !GITTICONFIGSETTINGS.AllowCommitGraphWrite || GITTICONFIGSETTINGS.MaxLogCount != GittiDefaultConfigSettings.MaxLogCount {
		t.Fatalf("missing values did not get their default: %+v", *GITTICONFIGSETTINGS)
	}
}

func TestRefreshIntervalsStayInASafeRange(t *testing.T) {
	tests := []struct {
		name                         string
		content                      string
		debounce, files, fetchRemote int
	}{
		{"negative", `{"file_watcher_debounce_milli_second": -1, "git_files_active_refresh_duration_milli_second": -1, "git_fetch_duration_milli_second": -1}`, 50, 500, 10000},
		{"too small", `{"file_watcher_debounce_milli_second": 1, "git_files_active_refresh_duration_milli_second": 1, "git_fetch_duration_milli_second": 1}`, 50, 500, 10000},
		{"in range", `{"file_watcher_debounce_milli_second": 300, "git_files_active_refresh_duration_milli_second": 1000, "git_fetch_duration_milli_second": 120000}`, 300, 1000, 120000},
		{"too large", `{"file_watcher_debounce_milli_second": 9000, "git_files_active_refresh_duration_milli_second": 9000}`, 1000, 5000, 60000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useTempConfig(t, tt.content)
			readConfig(t)
			got := *GITTICONFIGSETTINGS
			if got.FileWatcherDebounceMS != tt.debounce || got.GitFilesActiveRefreshDurationMS != tt.files || got.GitRemoteSyncStatusDurationMS != tt.fetchRemote {
				t.Fatalf("got %d/%d/%d, want %d/%d/%d", got.FileWatcherDebounceMS, got.GitFilesActiveRefreshDurationMS, got.GitRemoteSyncStatusDurationMS, tt.debounce, tt.files, tt.fetchRemote)
			}
		})
	}
}

func TestBrokenConfigIsReportedAndLeftUntouched(t *testing.T) {
	tests := []struct{ name, content, want string }{
		{"syntax", "{\n  \"language_code\": \"JA\",\n  \"max_log_count\": 5,,\n}", "line 3"},
		{"wrong type", "{\n  \"max_log_count\": \"many\"\n}", "line 2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := useTempConfig(t, tt.content)
			err := InitOrReadConfig()
			if err == nil || !strings.Contains(err.Error(), tt.want) || !strings.Contains(err.Error(), path) {
				t.Fatalf("expected an error naming %s and %s, got %v", path, tt.want, err)
			}
			if after, _ := os.ReadFile(path); string(after) != tt.content {
				t.Fatalf("the file was changed to:\n%s", after)
			}
		})
	}
}

func TestEmptyConfigStartsWithDefaults(t *testing.T) {
	path := useTempConfig(t, "\n")
	readConfig(t)
	if after, _ := os.ReadFile(path); !strings.Contains(string(after), `"language_code": "EN"`) {
		t.Fatalf("expected the defaults to be written, got:\n%s", after)
	}
}

func TestSavingKeepsSymlinkAndFileMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs symlink and file mode support")
	}
	path := useTempConfig(t, `{"language_code": "JA"}`)
	target := filepath.Join(t.TempDir(), "gitti.json")
	if err := os.Rename(path, target); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(target, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	readConfig(t)
	update(t, func(s *GittiConfigSettings) { s.Editor = "nano" })

	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the symlink was replaced: %v %v", info, err)
	}
	info, err := os.Stat(target)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the file mode changed: %v %v", info, err)
	}
	if saved, _ := os.ReadFile(target); !strings.Contains(string(saved), `"editor": "nano"`) {
		t.Fatalf("the change was not saved:\n%s", saved)
	}
	if leftovers, _ := filepath.Glob(filepath.Join(filepath.Dir(target), ".config-*")); len(leftovers) != 0 {
		t.Fatalf("temporary files left behind: %v", leftovers)
	}
}
