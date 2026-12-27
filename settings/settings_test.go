package settings

import (
	"os"
	"path/filepath"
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

func TestDisabledOptionsStayDisabledAfterRestart(t *testing.T) {
	useTempConfig(t, "")
	InitOrReadConfig()
	UpdateAutoUpdate(false)
	UpdateAllowCommitGraphWrite(false)

	for restart := 0; restart < 2; restart++ {
		InitOrReadConfig()
		if GITTICONFIGSETTINGS.AutoUpdate || GITTICONFIGSETTINGS.AllowCommitGraphWrite {
			t.Fatalf("disabled options came back after a restart: %+v", *GITTICONFIGSETTINGS)
		}
	}
}

func TestOptionsMissingFromTheFileGetTheirDefault(t *testing.T) {
	useTempConfig(t, `{"language_code": "JA", "auto_update": false}`)
	InitOrReadConfig()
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
			InitOrReadConfig()
			got := *GITTICONFIGSETTINGS
			if got.FileWatcherDebounceMS != tt.debounce || got.GitFilesActiveRefreshDurationMS != tt.files || got.GitRemoteSyncStatusDurationMS != tt.fetchRemote {
				t.Fatalf("got %d/%d/%d, want %d/%d/%d", got.FileWatcherDebounceMS, got.GitFilesActiveRefreshDurationMS, got.GitRemoteSyncStatusDurationMS, tt.debounce, tt.files, tt.fetchRemote)
			}
		})
	}
}
