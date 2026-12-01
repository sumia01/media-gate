package apiv1

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sumia01/media-gate/internal/auth"
	"github.com/sumia01/media-gate/internal/indexer"
	"github.com/sumia01/media-gate/internal/indexer/definitions"
	"github.com/sumia01/media-gate/internal/settings"
	"github.com/sumia01/media-gate/internal/store"
	"github.com/sumia01/media-gate/internal/store/sqlite"
)

func TestIndexerNFORouter(t *testing.T) {
	var upstreamCalls atomic.Int32
	track := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamCalls.Add(1)
		if r.URL.Path != "/ajax.php" || r.URL.Query().Get("action") != "nfo" {
			t.Error("unexpected non-metadata request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.URL.Query().Get("id") {
		case "12":
			fmt.Fprint(w, "<pre>Audio: English\nSubtitles: Hungarian (Forced), Hungarian\n&lt;script&gt;</pre>")
		case "13":
			w.WriteHeader(http.StatusNotFound)
		case "14":
			http.Error(w, "synthetic upstream body", http.StatusBadGateway)
		default:
			t.Error("unexpected tracker ID")
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer track.Close()
	dir := t.TempDir()
	err := definitions.SaveCache(dir, map[string][]byte{
		"ncore": []byte(fmt.Sprintf("id: ncore\nlinks: [%q]\nsearch:\n  path: torrents.php\n", track.URL)),
	})
	if err != nil {
		t.Fatal(err)
	}
	st, err := sqlite.New(filepath.Join(dir, "nfo.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	settingsSvc := settings.NewService(st, dir, nil, "nfo-test-key", http.DefaultClient)
	idxSvc, err := indexer.NewService(st, settingsSvc, dir)
	if err != nil {
		t.Fatal(err)
	}
	enabled := &store.Indexer{Name: "Enabled nCore", DefinitionID: "ncore", Settings: "{}"}
	disabled := &store.Indexer{Name: "Disabled nCore", DefinitionID: "ncore", Settings: "{}"}
	other := &store.Indexer{Name: "Other", DefinitionID: "other", Settings: "{}"}
	for _, idx := range []*store.Indexer{enabled, disabled, other} {
		if err := st.CreateIndexer(idx); err != nil {
			t.Fatal(err)
		}
	}
	disabled.Enabled = false
	if err := st.UpdateIndexer(disabled); err != nil {
		t.Fatal(err)
	}
	user := &store.User{Email: "reader@example.test", PasswordHash: "hash"}
	if err := st.CreateUser(user); err != nil {
		t.Fatal(err)
	}
	authSvc := auth.NewService(st, "nfo-test-key")
	token, err := authSvc.GenerateAccessToken(user)
	if err != nil {
		t.Fatal(err)
	}
	strict := NewStrictHandler(&Handlers{store: st, indexerSvc: idxSvc}, []StrictMiddlewareFunc{AdminMiddleware(authSvc)})
	router := auth.AuthMiddleware(authSvc)(HandlerWithOptions(strict, StdHTTPServerOptions{BaseURL: "/api/v1"}))
	request := func(id uint, torrentID string, authenticated bool, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/indexers/%d/nfo/%s", id, torrentID), nil)
		if authenticated {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("status %d, want %d: %s", w.Code, want, w.Body.String())
		}
		return w
	}

	request(enabled.ID, "12", false, http.StatusUnauthorized)
	request(enabled.ID, "abc%3Faction%3Ddownload", true, http.StatusBadRequest)
	request(disabled.ID, "12", true, http.StatusNotFound)
	request(other.ID, "12", true, http.StatusNotFound)
	request(999, "12", true, http.StatusNotFound)
	if upstreamCalls.Load() != 0 {
		t.Fatal("invalid, unauthenticated or unsupported reads reached the tracker")
	}
	w := request(enabled.ID, "12", true, http.StatusOK)
	var response ReleaseNfo
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Release.Audio) != 1 || response.Release.Audio[0] != "eng" ||
		len(response.Release.Subtitles) != 2 || response.Release.Subtitles[0] != (NfoSubtitle{Language: "hun", Forced: true}) ||
		response.Release.Subtitles[1] != (NfoSubtitle{Language: "hun"}) || response.Episodes == nil ||
		!strings.Contains(response.Text, "<script>") || strings.Contains(response.Text, "<pre>") {
		t.Fatalf("unexpected NFO: %+v", response)
	}
	request(enabled.ID, "13", true, http.StatusNotFound)
	w = request(enabled.ID, "14", true, http.StatusBadGateway)
	if strings.Contains(w.Body.String(), "synthetic upstream body") {
		t.Fatal("upstream error body exposed")
	}
}
