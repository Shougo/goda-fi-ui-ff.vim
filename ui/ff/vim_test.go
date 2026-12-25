package ff

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestVimPreview runs testdata/preview.vim in Vim ($GODA_VIM, or "vim" in
// $PATH) and Neovim ($GODA_NVIM, "nvim"), without a binary. The paths are
// given with "/": for the Vim of Git for Windows, a Unix one, a backslash is an
// escape.
func TestVimPreview(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	rtp := []string{filepath.ToSlash(root)}
	for _, m := range []string{"goda.vim", "goda-fi.vim"} {
		out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/Shougo/"+m).Output()
		if err != nil {
			t.Fatal(err)
		}
		rtp = append(rtp, filepath.ToSlash(strings.TrimSpace(string(out))))
	}
	for _, ed := range []struct {
		env, name, feature string
		args               []string
	}{
		{"GODA_VIM", "vim", "+eval", []string{"-N", "-u", "NONE", "-i", "NONE", "-es"}},
		{"GODA_NVIM", "nvim", "NVIM", []string{"--headless", "--clean"}},
	} {
		t.Run(ed.name, func(t *testing.T) {
			bin := os.Getenv(ed.env)
			if bin == "" {
				bin = ed.name
			}
			if out, err := exec.Command(bin, "--version").Output(); err != nil || !strings.Contains(string(out), ed.feature) {
				t.Skipf("no %s", ed.name)
			}
			dir := t.TempDir()
			result := filepath.Join(dir, "result")
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, bin, append(ed.args, "-S", "testdata/preview.vim")...)
			cmd.Env = append(os.Environ(), "GODA_RTP="+strings.Join(rtp, "\n"), "GODA_RESULT="+filepath.ToSlash(result), "GODA_DIR="+filepath.ToSlash(dir))
			out, err := cmd.CombinedOutput()
			got, readErr := os.ReadFile(result)
			if readErr != nil {
				t.Fatalf("no result: %v %v\n%s", err, readErr, out)
			}
			if s := strings.TrimSpace(string(got)); s != "ok" {
				t.Error(s)
			}
		})
	}
}
