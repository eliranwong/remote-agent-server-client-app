//go:build windows

package update

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

const swapScript = `
param(
  [string]$PidToWait,
  [string]$Dest,
  [string]$Staged,
  [string]$Record,
  [string]$Pending
)
Wait-Process -Id ([int]$PidToWait) -ErrorAction SilentlyContinue
$backup = "$Dest.previous"
if (Test-Path -LiteralPath $backup) { Remove-Item -LiteralPath $backup -Recurse -Force }
Move-Item -LiteralPath $Dest -Destination $backup -Force
try {
  Move-Item -LiteralPath $Staged -Destination $Dest -Force
  if ($Pending -and $Record) { Move-Item -LiteralPath $Pending -Destination $Record -Force }
  if (Test-Path -LiteralPath $backup) { Remove-Item -LiteralPath $backup -Recurse -Force }
} catch {
  if (Test-Path -LiteralPath $backup) { Move-Item -LiteralPath $backup -Destination $Dest -Force }
  exit 1
}
Start-Process -FilePath $Dest
`

func swapCommand(pid int, dest, staged, record, pending string) (string, []string, error) {
	f, err := os.CreateTemp("", "remote-agent-update-*.ps1")
	if err != nil {
		return "", nil, err
	}
	if _, err := f.WriteString(swapScript); err != nil {
		f.Close()
		return "", nil, err
	}
	if err := f.Close(); err != nil {
		return "", nil, err
	}
	args := []string{
		"-NoProfile",
		"-ExecutionPolicy", "Bypass",
		"-File", f.Name(),
		fmt.Sprint(pid),
		dest,
		staged,
		record,
		pending,
	}
	return "powershell", args, nil
}

func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
