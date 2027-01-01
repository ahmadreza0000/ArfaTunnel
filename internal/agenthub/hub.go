// Package agenthub registers outbound HTTPS nodes and records receipt of their heartbeats.
package agenthub

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

type Node struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Last int64  `json:"last"`
}
type entry struct {
	Node
	Key     string
	Invite  string
	Expires int64
}
type Hub struct {
	mu   sync.Mutex
	path string
}

func New(dir string) *Hub { return &Hub{path: filepath.Join(dir, "https-nodes.json")} }

var nameRE = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,62}$`)
var secretRE = regexp.MustCompile(`^[0-9a-f]{64}$`)

func digest(s string) string { b := sha256.Sum256([]byte(s)); return hex.EncodeToString(b[:]) }
func secret() string         { var b [32]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func (h *Hub) read() (map[string]entry, error) {
	m := map[string]entry{}
	b, e := os.ReadFile(h.path)
	if os.IsNotExist(e) {
		return m, nil
	}
	if e != nil {
		return nil, e
	}
	e = json.Unmarshal(b, &m)
	if m == nil {
		return nil, fmt.Errorf("empty node registry")
	}
	return m, e
}
func (h *Hub) write(m map[string]entry) error {
	f, e := os.CreateTemp(filepath.Dir(h.path), ".https-nodes-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(m)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), h.path)
}
func reply(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(data)
}
func body(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(&struct{}{}) != io.EOF {
		http.Error(w, "invalid request", 400)
		return false
	}
	return true
}
func (h *Hub) Admin(w http.ResponseWriter, r *http.Request) {
	var req struct{ Action, Name, ID string }
	if r.Method != "GET" && r.Method != "POST" {
		http.Error(w, "method", 405)
		return
	}
	if r.Method == "POST" && !body(w, r, &req) {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	m, e := h.read()
	if e != nil {
		http.Error(w, "registry unavailable", 500)
		return
	}
	now := time.Now().Unix()
	for id, n := range m {
		if n.Key == "" && n.Expires <= now {
			delete(m, id)
		}
	}
	if r.Method == "GET" {
		list := []Node{}
		for _, n := range m {
			list = append(list, n.Node)
		}
		sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
		reply(w, list)
		return
	}
	var out any = struct{}{}
	switch req.Action {
	case "invite":
		if !nameRE.MatchString(req.Name) {
			http.Error(w, "Use 1–63 letters, digits, dot, dash or underscore.", 400)
			return
		}
		for _, n := range m {
			if n.Name == req.Name {
				http.Error(w, "Name already in use.", 409)
				return
			}
		}
		if len(m) >= 256 {
			http.Error(w, "Node limit reached.", 409)
			return
		}
		code, id := secret(), secret()[:24]
		m[id] = entry{Node: Node{ID: id, Name: req.Name}, Invite: digest(code), Expires: now + 600}
		out = map[string]string{"code": id + "." + code}
	case "revoke":
		if _, ok := m[req.ID]; !ok {
			http.NotFound(w, r)
			return
		}
		delete(m, req.ID)
	default:
		http.Error(w, "unknown action", 400)
		return
	}
	if e = h.write(m); e != nil {
		http.Error(w, "registry write failed", 500)
		return
	}
	reply(w, out)
}
func (h *Hub) Agent(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method", 405)
		return
	}
	var req struct{ ID, Key string }
	if !body(w, r, &req) {
		return
	}
	auth := r.Header.Get("Authorization")
	token, ok := strings.CutPrefix(auth, "Bearer ")
	if !ok || !secretRE.MatchString(token) {
		http.Error(w, "unauthorized", 401)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	m, e := h.read()
	if e != nil {
		http.Error(w, "registry unavailable", 500)
		return
	}
	n, ok := m[req.ID]
	now := time.Now().Unix()
	if !ok {
		http.Error(w, "unauthorized", 401)
		return
	}
	if req.Key != "" {
		if !secretRE.MatchString(req.Key) || n.Key != "" || n.Expires <= now || n.Invite != digest(token) {
			http.Error(w, "invalid or expired invite", 401)
			return
		}
		n.Key = digest(req.Key)
		n.Invite = ""
		n.Expires = 0
	} else if n.Key != digest(token) {
		http.Error(w, "unauthorized", 401)
		return
	}
	n.Last = now
	m[req.ID] = n
	if h.write(m) != nil {
		http.Error(w, "registry write failed", 500)
		return
	}
	reply(w, map[string]string{"name": n.Name})
}
