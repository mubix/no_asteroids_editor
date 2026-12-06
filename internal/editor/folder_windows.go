//go:build windows

package editor

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
)

func NativeFolderPickerAvailable() bool { return true }

// Windows PowerShell and WinForms ship with Windows. No user-supplied text is
// interpolated into the command; the dialog returns only the selected path.
func ChooseFolder(ctx context.Context) (string, error) {
	const script = `[Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false)
Add-Type -AssemblyName System.Windows.Forms
$picker = New-Object System.Windows.Forms.FolderBrowserDialog
$owner = New-Object System.Windows.Forms.Form
try {
  $picker.Description = 'Choose a Steam, userdata, or No Asteroids save folder'
  $picker.ShowNewFolderButton = $false
  $owner.TopMost = $true
  $owner.ShowInTaskbar = $false
  $owner.Opacity = 0
  $owner.Show()
  if ($picker.ShowDialog($owner) -eq [System.Windows.Forms.DialogResult]::OK) {
    [Console]::Write($picker.SelectedPath)
  }
} finally { $picker.Dispose(); $owner.Dispose() }`
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-STA", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("could not open the folder picker; paste the folder path instead: %w", err)
	}
	return strings.TrimSpace(strings.TrimPrefix(string(output), "\ufeff")), nil
}
