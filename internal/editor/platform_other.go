//go:build !windows

package editor

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func DefaultRoots() []string {
	h, _ := os.UserHomeDir()
	return []string{filepath.Join(h, ".steam", "steam"), filepath.Join(h, ".local", "share", "Steam"), filepath.Join(h, "Library", "Application Support", "Steam")}
}
func OpenBrowser(url string) error {
	if runtime.GOOS == "darwin" {
		return exec.Command("open", url).Run()
	}
	return exec.Command("xdg-open", url).Run()
}
func replaceFile(from, to string) error { return os.Rename(from, to) }
