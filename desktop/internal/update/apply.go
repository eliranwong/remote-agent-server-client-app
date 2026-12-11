package update

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
)

// Apply downloads the published zip and launches a detached swap script that replaces
// the running binary/app bundle once this process exits, then relaunches it.
func Apply(ctx context.Context, userDir string) error {
	dest, kind, ok := installTarget()
	if !ok {
		return fmt.Errorf("this copy is not the installed app")
	}
	remote, err := published(ctx)
	if err != nil {
		return err
	}
	if remote.SHA == "" {
		return fmt.Errorf("the published build has no version")
	}
	saved := loadRecord(userDir)
	if saved.SHA == remote.SHA {
		return fmt.Errorf("this is already the published build")
	}
	parent := filepath.Dir(dest)
	if err := canWrite(parent); err != nil {
		return err
	}
	zipPath, err := download(ctx, remote.DownloadURL)
	if err != nil {
		return err
	}
	defer os.Remove(zipPath)
	staged, err := stage(zipPath, kind)
	if err != nil {
		return err
	}
	pending := recordPath(userDir) + ".pending"
	if err := os.MkdirAll(userDir, 0o755); err != nil {
		return err
	}
	raw := []byte(fmt.Sprintf("{\"sha\":%q,\"path\":%q}\n", remote.SHA, dest))
	if err := os.WriteFile(pending, raw, 0o644); err != nil {
		return err
	}
	return startSwap(os.Getpid(), dest, staged, recordPath(userDir), pending)
}

func canWrite(dir string) error {
	f, err := os.CreateTemp(dir, ".remote-agent-update-*")
	if err != nil {
		return fmt.Errorf("the app folder cannot be updated (check write permissions)")
	}
	name := f.Name()
	f.Close()
	os.Remove(name)
	return nil
}

func download(ctx context.Context, rawURL string) (string, error) {
	if !trustedDownload(rawURL) {
		return "", fmt.Errorf("unexpected download url")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "RemoteAgentClient")
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download status %d", res.StatusCode)
	}
	out, err := os.CreateTemp("", "remote-agent-update-*.zip")
	if err != nil {
		return "", err
	}
	defer out.Close()
	n, err := io.Copy(out, io.LimitReader(res.Body, 250<<20))
	if err != nil {
		os.Remove(out.Name())
		return "", err
	}
	if n < 1024 {
		os.Remove(out.Name())
		return "", fmt.Errorf("the download was empty")
	}
	return out.Name(), nil
}

func stage(zipPath, kind string) (string, error) {
	dest, err := os.MkdirTemp("", "remote-agent-staged-*")
	if err != nil {
		return "", err
	}
	if err := unzip(zipPath, dest); err != nil {
		os.RemoveAll(dest)
		return "", err
	}
	switch kind {
	case "app":
		app := filepath.Join(dest, "RemoteAgentClient.app")
		bin := filepath.Join(app, "Contents", "MacOS", "RemoteAgentClient")
		if _, err := os.Stat(bin); err != nil {
			os.RemoveAll(dest)
			return "", fmt.Errorf("the macOS archive has no RemoteAgentClient.app")
		}
		return app, nil
	default:
		name := "RemoteAgentClient"
		if runtime.GOOS == "windows" {
			name = "RemoteAgentClient.exe"
		}
		bin := filepath.Join(dest, name)
		if _, err := os.Stat(bin); err != nil {
			os.RemoveAll(dest)
			return "", fmt.Errorf("the archive has no %s binary", name)
		}
		return bin, nil
	}
}

func unzip(zipPath, dest string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()
	dest = filepath.Clean(dest)
	for _, file := range zr.File {
		rel, err := safeZipPath(file.Name)
		if err != nil {
			return err
		}
		if rel == "" {
			continue
		}
		target := filepath.Join(dest, filepath.FromSlash(rel))
		if !strings.HasPrefix(target, dest+string(os.PathSeparator)) && target != dest {
			return fmt.Errorf("unsafe zip path %q", file.Name)
		}
		if file.FileInfo().IsDir() || strings.HasSuffix(file.Name, "/") {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := writeZipFile(file, target); err != nil {
			return err
		}
	}
	return nil
}

func safeZipPath(name string) (string, error) {
	name = strings.ReplaceAll(name, "\\", "/")
	name = strings.TrimPrefix(name, "/")
	if name == "" {
		return "", nil
	}
	clean := path.Clean(name)
	if clean == "." {
		return "", nil
	}
	if clean == ".." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") {
		return "", fmt.Errorf("unsafe zip path %q", name)
	}
	return clean, nil
}

func writeZipFile(file *zip.File, target string) error {
	rc, err := file.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	mode := file.Mode().Perm()
	if mode == 0 {
		mode = 0o644
	}
	base := path.Base(file.Name)
	if base == "RemoteAgentClient" || base == "RemoteAgentClient.exe" || strings.Contains(strings.ReplaceAll(file.Name, "\\", "/"), "/MacOS/") {
		mode |= 0o755
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, rc)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func installTarget() (string, string, bool) {
	exe, err := os.Executable()
	if err != nil {
		return "", "", false
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	switch runtime.GOOS {
	case "darwin":
		if filepath.Base(exe) != "RemoteAgentClient" {
			return "", "", false
		}
		macOS := filepath.Dir(exe)
		contents := filepath.Dir(macOS)
		app := filepath.Dir(contents)
		if filepath.Base(macOS) != "MacOS" || filepath.Base(contents) != "Contents" || filepath.Base(app) != "RemoteAgentClient.app" {
			return "", "", false
		}
		return app, "app", true
	case "windows":
		if !strings.EqualFold(filepath.Base(exe), "RemoteAgentClient.exe") {
			return "", "", false
		}
		return exe, "file", true
	case "linux":
		if filepath.Base(exe) != "RemoteAgentClient" {
			return "", "", false
		}
		return exe, "file", true
	default:
		return "", "", false
	}
}

func startSwap(pid int, dest, staged, record, pending string) error {
	script, args, err := swapCommand(pid, dest, staged, record, pending)
	if err != nil {
		return err
	}
	cmd := exec.Command(script, args...)
	detach(cmd)
	return cmd.Start()
}
