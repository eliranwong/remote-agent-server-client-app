//go:build !windows

package update

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

const swapScript = `#!/bin/sh
pid="$1"
dest="$2"
staged="$3"
record="$4"
pending="$5"
while kill -0 "$pid" 2>/dev/null; do
  sleep 0.3
done
backup="${dest}.previous"
rm -rf "$backup"
mv "$dest" "$backup" || exit 1
mv "$staged" "$dest" || { mv "$backup" "$dest"; exit 1; }
rm -rf "$backup"
if [ -n "$pending" ] && [ -n "$record" ]; then
  mv "$pending" "$record"
fi
case "$(uname)" in
  Darwin)
    xattr -dr com.apple.quarantine "$dest" 2>/dev/null || true
    open "$dest"
    ;;
  *)
    chmod +x "$dest"
    nohup "$dest" >/dev/null 2>&1 &
    ;;
esac
`

func swapCommand(pid int, dest, staged, record, pending string) (string, []string, error) {
	f, err := os.CreateTemp("", "remote-agent-update-*.sh")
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
	if err := os.Chmod(f.Name(), 0o700); err != nil {
		return "", nil, err
	}
	return f.Name(), []string{fmt.Sprint(pid), dest, staged, record, pending}, nil
}

func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}
