//go:build !windows

package editor

import (
	"context"
	"errors"
)

func NativeFolderPickerAvailable() bool { return false }
func ChooseFolder(context.Context) (string, error) {
	return "", errors.New("paste a folder path on this platform")
}
