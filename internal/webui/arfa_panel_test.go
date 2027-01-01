package webui

import (
	"io/fs"
	"strings"
	"testing"
)

func TestArfaManagedServersNavigationAndConsent(t *testing.T) {
	loadPanel()
	for file, markers := range map[string][]string{
		"index.html":          {"<title>ArfaTunnel</title>", `data-dock="/servers"`},
		"js/views/servers.js": {`name="install" value="1"`, "Install ArfaTunnel if missing?", "Panel → server (ICMP)", "previous readings may be stale"},
	} {
		data, err := fs.ReadFile(panelRoot, file)
		if err != nil {
			t.Fatal(err)
		}
		for _, marker := range markers {
			if !strings.Contains(string(data), marker) {
				t.Errorf("%s missing %q", file, marker)
			}
		}
	}
}
