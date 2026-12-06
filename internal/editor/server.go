package editor

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed web/*
var assets embed.FS

type Server struct {
	Host         string
	Token        string
	Roots        []string
	Quit         func()
	BuildVersion string
	PickFolder   func(context.Context) (string, error)
	pickerMu     sync.Mutex
	mu           sync.Mutex
	slots        map[string]Slot
}

type request struct {
	Folder    string   `json:"folder"`
	ID        string   `json:"id"`
	Version   string   `json:"version"`
	Changes   []Change `json:"changes"`
	Backup    string   `json:"backup"`
	Confirmed bool     `json:"confirmed"`
}

func (s *Server) Handler() http.Handler {
	web, _ := fs.Sub(assets, "web")
	static := http.FileServer(http.FS(web))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
		if r.Host != s.Host {
			http.Error(w, "Unexpected host", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+s.Host {
			http.Error(w, "Unexpected origin", http.StatusForbidden)
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			if r.Method != "GET" && r.Method != "HEAD" {
				http.Error(w, "Method not allowed", 405)
				return
			}
			if r.URL.Path != "/" && r.URL.Path != "/app.js" && r.URL.Path != "/style.css" && r.URL.Path != "/icon.svg" {
				http.NotFound(w, r)
				return
			}
			static.ServeHTTP(w, r)
			return
		}
		if r.Method != "POST" {
			http.Error(w, "Use POST", 405)
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Editor-Token")), []byte(s.Token)) != 1 || s.Token == "" {
			http.Error(w, "Reopen the address printed by the editor to connect this tab.", 403)
			return
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			http.Error(w, "Expected application/json", 415)
			return
		}
		var q request
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		dec.DisallowUnknownFields()
		if e := dec.Decode(&q); e != nil {
			http.Error(w, "Invalid request: "+e.Error(), 400)
			return
		}
		if e := dec.Decode(&struct{}{}); e != io.EOF {
			http.Error(w, "Unexpected request data", 400)
			return
		}
		if r.URL.Path == "/api/info" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"version": s.BuildVersion, "folderPicker": s.PickFolder != nil || NativeFolderPickerAvailable()})
			return
		}
		if r.URL.Path == "/api/choose-folder" {
			if !s.pickerMu.TryLock() {
				http.Error(w, "A folder picker is already open", 409)
				return
			}
			defer s.pickerMu.Unlock()
			pick := s.PickFolder
			if pick == nil {
				pick = ChooseFolder
			}
			ctx, cancel := context.WithTimeout(r.Context(), 75*time.Second)
			defer cancel()
			folder, err := pick(ctx)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"folder": folder})
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		var result any
		var err error
		switch r.URL.Path {
		case "/api/scan":
			if len(q.Folder) > 4096 {
				err = errors.New("folder path is too long")
				break
			}
			roots := append([]string{}, s.Roots...)
			if q.Folder != "" {
				roots = []string{q.Folder}
			}
			list, warnings := Discover(roots)
			if s.slots == nil {
				s.slots = map[string]Slot{}
			}
			for _, slot := range list {
				s.slots[slot.ID] = slot
			}
			result = map[string]any{"slots": list, "warnings": warnings}
		case "/api/load":
			result, err = s.load(q.ID)
		case "/api/preview-restore":
			slot, ok := s.slots[q.ID]
			if !ok {
				err = errors.New("scan and select a save first")
				break
			}
			result, err = PreviewRestore(slot.Path, q.Version, q.Backup)
		case "/api/write", "/api/restore":
			if !q.Confirmed {
				err = errors.New("confirm the game is closed and Steam has finished syncing")
				break
			}
			slot, ok := s.slots[q.ID]
			if !ok {
				err = errors.New("scan and select a save first")
				break
			}
			if r.URL.Path == "/api/write" && q.Backup != "" {
				err = errors.New("unexpected backup ID")
				break
			}
			if r.URL.Path == "/api/restore" && (q.Backup == "" || len(q.Changes) > 0) {
				err = errors.New("choose a backup without pending edits")
				break
			}
			var id string
			id, err = WriteSlot(slot.Path, q.Version, q.Changes, q.Backup)
			if err != nil {
				break
			}
			result = map[string]any{"backup": id, "backupFolder": filepath.Join(filepath.Dir(slot.Path), backupDir)}
		case "/api/quit":
			result = map[string]any{"closed": true}
			if s.Quit != nil {
				defer s.Quit()
			}
		default:
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
}

func (s *Server) load(id string) (any, error) {
	slot, ok := s.slots[id]
	if !ok {
		return nil, errors.New("scan and select a save first")
	}
	snap, e := readSnapshot(slot.Path)
	if e != nil {
		return nil, e
	}
	if info, err := os.Stat(slot.Path); err == nil {
		slot.Modified = info.ModTime().UTC()
	}
	return map[string]any{"slot": slot, "version": snap.Version, "summary": snap.Doc.Summary(), "supported": snap.Doc.Supported(), "fields": snap.Doc.Fields(), "world": snap.Info, "backups": listBackups(slot.Path), "backupFolder": filepath.Join(filepath.Dir(slot.Path), backupDir)}, nil
}
