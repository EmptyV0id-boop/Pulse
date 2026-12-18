package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var shortcutLock sync.Mutex

// Use the shell's per-user Programs folder, including redirected profiles.
// Paths are data in the child environment, never interpolated into script text.
const shortcutScript = `
$ErrorActionPreference = 'Stop'
$folder = $env:PULSE_LINK_DIR
if (!$folder) { $folder = [Environment]::GetFolderPath('Programs', 'Create') }
if (!$folder) { throw 'No Programs folder' }
$path = Join-Path $folder 'Pulse.lnk'
$target = $env:PULSE_LINK_EXE
$description = 'Pulse - Gaming performance dashboard'
$shell = New-Object -ComObject WScript.Shell
$link = $shell.CreateShortcut($path)
if (Test-Path -LiteralPath $path) {
  if ($link.Description -ne $description -or $link.Arguments) { throw 'Shortcut name in use' }
}
$link.TargetPath = $target
$link.WorkingDirectory = [IO.Path]::GetDirectoryName($target)
$link.Description = $description
$link.IconLocation = $target + ',0'
$link.Save()
$saved = $shell.CreateShortcut($path)
if (!$saved.TargetPath -or $saved.Description -ne $description -or $saved.Arguments) { throw 'Shortcut verification failed' }
[Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
[Console]::Write($saved.TargetPath)
`

func writeShortcut(exe, folder string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := hidden(ctx, filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", shortcutScript)
	cmd.Env = append(os.Environ(), "PULSE_LINK_EXE="+exe, "PULSE_LINK_DIR="+folder)
	out, err := cmd.Output()
	if err != nil {
		if e, ok := err.(*exec.ExitError); ok {
			return fmt.Errorf("%w: %s", err, e.Stderr)
		}
		return err
	}
	// The shell can expand short folder names. Compare file identities.
	original, err := os.Stat(exe)
	if err != nil {
		return err
	}
	saved, err := os.Stat(string(out))
	if err != nil {
		return err
	}
	if !os.SameFile(original, saved) {
		return fmt.Errorf("shortcut points to %q instead of %q", out, exe)
	}
	return nil
}

func startMenu(force bool) error {
	shortcutLock.Lock()
	defer shortcutLock.Unlock()
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	root, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	marker := filepath.Join(root, "Pulse", "start-menu.txt")
	// Respect manual removal. Repoint our shortcut if the portable app moves.
	if b, err := os.ReadFile(marker); !force && err == nil && strings.EqualFold(string(b), exe) {
		return nil
	}
	if err := writeShortcut(exe, ""); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(marker), 0700); err == nil {
		_ = os.WriteFile(marker, []byte(exe), 0600)
	}
	return nil
}
