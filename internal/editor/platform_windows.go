//go:build windows

package editor

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"unsafe"
)

func DefaultRoots() []string {
	roots := []string{}
	for _, key := range []string{`HKCU\Software\Valve\Steam`, `HKLM\SOFTWARE\WOW6432Node\Valve\Steam`, `HKLM\SOFTWARE\Valve\Steam`} {
		cmd := exec.Command("reg.exe", "query", key)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if b, e := cmd.Output(); e == nil {
			re := regexp.MustCompile(`(?mi)^\s*(?:SteamPath|InstallPath)\s+REG_SZ\s+(.+?)\s*$`)
			for _, m := range re.FindAllStringSubmatch(string(b), -1) {
				roots = append(roots, strings.TrimSpace(m[1]))
			}
		}
	}
	for _, key := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if p := os.Getenv(key); p != "" {
			roots = append(roots, filepath.Join(p, "Steam"))
		}
	}
	roots = append(roots, `C:\Program Files (x86)\Steam`, `C:\Program Files\Steam`)
	return roots
}

func OpenBrowser(url string) error {
	cmd := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}

// Replace within the same directory, including existing files, without deleting first.
func replaceFile(from, to string) error {
	f, e := syscall.UTF16PtrFromString(from)
	if e != nil {
		return e
	}
	t, e := syscall.UTF16PtrFromString(to)
	if e != nil {
		return e
	}
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("MoveFileExW")
	r, _, err := proc.Call(uintptr(unsafe.Pointer(f)), uintptr(unsafe.Pointer(t)), uintptr(0x1|0x8))
	if r == 0 {
		return err
	}
	return nil
}
