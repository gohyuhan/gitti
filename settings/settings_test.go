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
