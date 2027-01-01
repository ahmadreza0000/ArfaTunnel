package node

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/backpack/backpack/internal/app"
)

// A fresh install only: stage, verify checksum, test execution, then publish
// atomically without overwriting an existing file. Never downloads software.
func arfaInstallCommand(digest, machine string) string {
	return `set -eu; umask 077; test "$(id -u)" = 0 || { echo "root SSH required" >&2; exit 1; }; test "$(uname -s)" = Linux; test "$(uname -m)" = ` + quote(machine) + ` || { echo "architecture mismatch" >&2; exit 1; }; dest=` + quote(app.BinPath) + `; test ! -e "$dest" && test ! -L "$dest" || { echo "ArfaTunnel already exists; refusing to overwrite" >&2; exit 1; }; stage=$(mktemp /usr/local/bin/.arfatunnel.XXXXXX); trap 'rm -f -- "$stage"' EXIT; cat > "$stage"; actual=$(sha256sum "$stage"); actual=${actual%% *}; test "$actual" = ` + quote(digest) + ` || { echo "checksum mismatch" >&2; exit 1; }; chmod 0755 "$stage"; "$stage" -v >/dev/null; if test -L /etc/arfatunnel; then echo "unsafe configuration path" >&2; exit 1; fi; install -d -m 0700 /etc/arfatunnel; ln -- "$stage" "$dest"; echo "ArfaTunnel installed; SHA256 verified; no services enabled"`
}

func (r *SSHRunner) installArfa(name string) (string, error) {
	t, err := targetFor(name)
	if err != nil {
		return "", err
	}
	if err := ValidateFingerprint(t.Fingerprint); err != nil {
		return "", err
	}
	machine := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[runtime.GOARCH]
	if runtime.GOOS != "linux" || machine == "" {
		return "", fmt.Errorf("same-architecture Linux amd64/arm64 builds only")
	}
	// /proc/self/exe is the actual running image, not a path that may have
	// been swapped by an update. A bounded size avoids uncontrolled allocation.
	f, err := os.Open("/proc/self/exe")
	if err != nil {
		return "", err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", err
	}
	if st.Size() <= 0 || st.Size() > 128<<20 {
		return "", fmt.Errorf("unexpected local binary size")
	}
	data, err := os.ReadFile("/proc/self/exe")
	if err != nil {
		return "", err
	}
	if int64(len(data)) != st.Size() {
		return "", fmt.Errorf("local binary changed")
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	c, err := r.clientFor(name)
	if err != nil {
		return "", err
	}
	arch, err := runOver(context.Background(), c, "uname -sm", nil)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(lastLine(string(arch))) != "Linux "+machine {
		return "", fmt.Errorf("remote architecture does not match local binary")
	}
	r.onLog("ArfaTunnel: verified SSH identity and architecture for " + name + "; transferring current binary")
	updateProgress(name, "transferring", 0, int64(len(data)), false)
	out, err := runSSHReader(context.Background(), c, arfaInstallCommand(digest, machine), &arfaProgressReader{name: name, body: bytes.NewReader(data), total: int64(len(data))}, sshInstallTimeout, true)
	if err != nil {
		return string(out), fmt.Errorf("installing ArfaTunnel on %s failed: %w", name, err)
	}
	updateProgress(name, "verified", int64(len(data)), int64(len(data)), false)
	r.onLog("ArfaTunnel: verified checksum and installed binary on " + name)
	return string(out), nil
}
