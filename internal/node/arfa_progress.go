package node

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

type DeploymentProgress struct {
	Stage       string    `json:"stage"`
	Transferred int64     `json:"transferred"`
	Total       int64     `json:"total"`
	Active      bool      `json:"active"`
	At          time.Time `json:"at"`
}

var installProgress = struct {
	sync.Mutex
	entries map[string]DeploymentProgress
}{entries: make(map[string]DeploymentProgress)}

func BeginInstallProgress(name string) error {
	if err := validName(name); err != nil {
		return err
	}
	name = strings.ToLower(name)
	installProgress.Lock()
	defer installProgress.Unlock()
	for k, v := range installProgress.entries {
		if !v.Active && time.Since(v.At) > time.Hour {
			delete(installProgress.entries, k)
		}
	}
	if installProgress.entries[name].Active {
		return fmt.Errorf("deployment already active for this server")
	}
	if len(installProgress.entries) >= 1000 {
		return fmt.Errorf("deployment history busy; try again later")
	}
	installProgress.entries[name] = DeploymentProgress{Stage: "checking", Active: true, At: time.Now()}
	return nil
}

func InstallProgress(name string) DeploymentProgress {
	installProgress.Lock()
	defer installProgress.Unlock()
	return installProgress.entries[strings.ToLower(name)]
}
func updateProgress(name, stage string, sent, total int64, done bool) {
	installProgress.Lock()
	defer installProgress.Unlock()
	key := strings.ToLower(name)
	if !installProgress.entries[key].Active {
		return
	}
	installProgress.entries[key] = DeploymentProgress{Stage: stage, Transferred: sent, Total: total, Active: !done, At: time.Now()}
}
func FinishInstallProgress(name string, success bool) {
	p := InstallProgress(name)
	stage := "failed"
	if success {
		stage = "joined"
	}
	updateProgress(name, stage, p.Transferred, p.Total, true)
}

type arfaProgressReader struct {
	name        string
	body        io.Reader
	sent, total int64
}

func (r *arfaProgressReader) Read(b []byte) (int, error) {
	n, err := r.body.Read(b)
	r.sent += int64(n)
	updateProgress(r.name, "transferring", r.sent, r.total, false)
	return n, err
}
