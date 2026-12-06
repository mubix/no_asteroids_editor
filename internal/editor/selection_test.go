package editor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testAPI(s *Server, action string, body any, token string) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	r := httptest.NewRequest(http.MethodPost, "http://"+s.Host+"/api/"+action, strings.NewReader(string(b)))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Editor-Token", token)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	return w
}

func TestFolderPickerAuthenticationCancellationAndIsolation(t *testing.T) {
	calls := 0
	s := &Server{Host: "127.0.0.1:5555", Token: "test", BuildVersion: "test-build", PickFolder: func(ctx context.Context) (string, error) {
		calls++
		if _, ok := ctx.Deadline(); !ok {
			t.Error("no picker deadline")
		}
		return "", nil
	}}
	if w := testAPI(s, "choose-folder", map[string]any{}, ""); w.Code != 403 || calls != 0 {
		t.Fatal("unauthenticated picker")
	}
	if w := testAPI(s, "choose-folder", map[string]any{}, s.Token); w.Code != 200 || !strings.Contains(w.Body.String(), `"folder":""`) {
		t.Fatal(w.Body.String())
	}
	s.pickerMu.Lock()
	if w := testAPI(s, "choose-folder", map[string]any{}, s.Token); w.Code != 409 {
		t.Error("duplicate picker accepted")
	}
	if w := testAPI(s, "info", map[string]any{}, s.Token); w.Code != 200 || !strings.Contains(w.Body.String(), `"version":"test-build"`) {
		t.Error(w.Body.String())
	}
	s.pickerMu.Unlock()
	if calls != 1 {
		t.Fatalf("picker calls %d", calls)
	}
}

func TestNewestSaveFirstAndExplicitFolderScan(t *testing.T) {
	first, _, _ := fixture(t)
	second, _, _ := fixture(t)
	older := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	newer := older.Add(time.Hour)
	if err := os.Chtimes(first, older, older); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(second, newer, newer); err != nil {
		t.Fatal(err)
	}
	slots, _ := Discover([]string{filepath.Dir(first), filepath.Dir(second)})
	if len(slots) != 2 || !slots[0].Modified.Equal(newer) || !slots[1].Modified.Equal(older) {
		t.Fatalf("unexpected order: %+v", slots)
	}
	s := &Server{Host: "127.0.0.1:5555", Token: "test", Roots: []string{filepath.Dir(first)}}
	w := testAPI(s, "scan", map[string]string{"folder": filepath.Dir(second)}, s.Token)
	var result struct{ Slots []Slot }
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || len(result.Slots) != 1 || result.Slots[0].ID != slots[0].ID {
		t.Fatalf("explicit scan mixed roots: %s", w.Body.String())
	}
}
