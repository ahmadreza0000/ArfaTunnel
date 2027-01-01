package node

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestArfaVerifiedFingerprint(t *testing.T) {
	good := "SHA256:" + base64.RawStdEncoding.EncodeToString(make([]byte, 32))
	if err := ValidateFingerprint(good); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "SHA256:abc", good + "=", good + ";echo bad"} {
		if ValidateFingerprint(bad) == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}
func TestArfaInstallCommandSafety(t *testing.T) {
	cmd := arfaInstallCommand(strings.Repeat("a", 64), "x86_64")
	for _, want := range []string{"sha256sum", "test ! -e", "test ! -L", "ln --", "/usr/local/bin/arfatunnel", "/etc/arfatunnel", "uname -m", "id -u"} {
		if !strings.Contains(cmd, want) {
			t.Fatalf("missing %s", want)
		}
	}
	for _, bad := range []string{"curl ", "wget ", "systemctl", "ufw ", "/usr/local/bin/backpack"} {
		if strings.Contains(cmd, bad) {
			t.Fatalf("unexpected %s", bad)
		}
	}
}

func TestArfaDeploymentProgress(t *testing.T) {
	name := "ArfaProgressTest"
	if err := BeginInstallProgress(name); err != nil {
		t.Fatal(err)
	}
	defer FinishInstallProgress(name, false)
	if BeginInstallProgress(name) == nil {
		t.Fatal("duplicate operation accepted")
	}
	r := &arfaProgressReader{name: name, body: strings.NewReader("abc"), total: 3}
	buf := make([]byte, 3)
	if n, err := r.Read(buf); n != 3 || err != nil {
		t.Fatalf("%d %v", n, err)
	}
	p := InstallProgress(name)
	if p.Transferred != 3 || !p.Active || p.Stage != "transferring" {
		t.Fatalf("%+v", p)
	}
	FinishInstallProgress(name, true)
	if p = InstallProgress(name); p.Active || p.Stage != "joined" {
		t.Fatalf("%+v", p)
	}
}
