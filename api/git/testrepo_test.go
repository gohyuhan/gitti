package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
)

// testRepo is a scratch repository with isolated git config, with the global
// executor pointed at it.
type testRepo struct {
	t       *testing.T
	dir     string
	logChan chan string
	logger  *logging.GittiLogging
	lock    *GitProcessLock
}

func newTestRepo(t *testing.T) *testRepo {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "Test")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "Test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.com")
	t.Setenv("GIT_EDITOR", "true")
	r := &testRepo{t: t, dir: t.TempDir(), logChan: make(chan string, 1000)}
	r.git("init", "-q", "-b", "main")
	r.git("config", "commit.gpgsign", "false")

	i18n.InitGittiLanguageMapping("EN")
	executor.InitCmdExecutor(r.dir)
	r.logger = logging.InitGittiLogging(100, r.logChan, 10)
	r.lock = InitGitProcessLock(r.logger)
	return r
}

// git runs a git command in the repo and fails the test on error.
func (r *testRepo) git(args ...string) string {
	r.t.Helper()
	out, err := r.gitErr(args...)
	if err != nil {
		r.t.Fatalf("git %v failed: %v: %s", args, err, out)
	}
	return out
}

// gitErr runs a git command in the repo and returns its trimmed combined output.
func (r *testRepo) gitErr(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// gitInput runs a git command in the repo with input as its stdin, fails the test on error and
// returns its trimmed combined output.
func (r *testRepo) gitInput(input string, args ...string) string {
	r.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v failed: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (r *testRepo) write(name, content string) {
	r.t.Helper()
	path := filepath.Join(r.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *testRepo) commit(name, content, message string) {
	r.t.Helper()
	r.write(name, content)
	r.git("add", "--", name)
	r.git("commit", "-q", "-m", message)
}
