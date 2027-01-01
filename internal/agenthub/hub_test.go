package agenthub

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPairingLifecycle(t *testing.T) {
	dir := t.TempDir()
	h := New(dir)
	call := func(admin bool, req, token string) (int, string) {
		r := httptest.NewRequest("POST", "/", strings.NewReader(req))
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		if admin {
			h.Admin(w, r)
		} else {
			h.Agent(w, r)
		}
		return w.Code, w.Body.String()
	}
	status, out := call(true, `{"action":"invite","name":"smoke"}`, "")
	if status != 200 {
		t.Fatal(status)
	}
	var data map[string]string
	json.Unmarshal([]byte(out), &data)
	id, code, _ := strings.Cut(data["code"], ".")
	key := strings.Repeat("b", 64)
	join := `{"id":"` + id + `","key":"` + key + `"}`
	beat := `{"id":"` + id + `"}`
	if s, _ := call(false, join, code); s != 200 {
		t.Fatal("pair", s)
	}
	if s, _ := call(false, join, code); s != 401 {
		t.Fatal("replay", s)
	}
	h = New(dir)
	if s, _ := call(false, beat, key); s != 200 {
		t.Fatal("persisted heartbeat", s)
	}
	if s, _ := call(true, `{"action":"revoke","id":"`+id+`"}`, ""); s != 200 {
		t.Fatal("revoke", s)
	}
	if s, _ := call(false, beat, key); s != 401 {
		t.Fatal("revoked heartbeat", s)
	}
}
