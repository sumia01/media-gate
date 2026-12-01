package cardigann

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

func TestNCoreNFOUsesAuthenticatedSearchSession(t *testing.T) {
	var logins, lookups, downloads atomic.Int32
	tracker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login.php":
			if r.Method == http.MethodPost {
				http.SetCookie(w, &http.Cookie{Name: "session", Value: strconv.Itoa(int(logins.Add(1))), Path: "/"})
			}
		case "/torrents.php":
			cookie, err := r.Cookie("session")
			if err != nil || cookie.Value != "1" {
				t.Error("search did not use authenticated session")
			}
			fmt.Fprint(w, `<ul>
<li><a href="/torrents.php?action=details&amp;id=12">Release 12</a></li>
<li><a href="https://other.example/torrents.php?action=details&amp;id=34">External details</a></li>
<li><a href="/torrents.php?action=details&amp;id=1&amp;id=2">Ambiguous details</a></li>
</ul>`)
		case "/ajax.php":
			q := r.URL.Query()
			if r.Method != http.MethodGet || q.Get("action") != "nfo" || q.Get("details") != "1" {
				t.Error("unexpected metadata request")
			}
			cookie, err := r.Cookie("session")
			count := lookups.Add(1)
			switch {
			case err != nil:
				t.Error("NFO request has no cookie")
				w.WriteHeader(http.StatusForbidden)
			case count == 1 && cookie.Value == "1":
				http.Redirect(w, r, "/login.php", http.StatusFound)
			case q.Get("id") == "12" && cookie.Value == "2":
				fmt.Fprint(w, `<div>Outside the NFO</div><pre>Audio: English<br>Subtitles: <span>Hungarian</span> &amp; English<script>ignore()</script></pre>`)
			case q.Get("id") == "13":
				fmt.Fprint(w, `<p>No NFO</p>`)
			case q.Get("id") == "14":
				http.Redirect(w, r, "/download", http.StatusFound)
			case q.Get("id") == "15":
				fmt.Fprint(w, `<pre>`+strings.Repeat("a", 512<<10)+`</pre>`)
			default:
				t.Error("unexpected torrent or stale session")
				w.WriteHeader(http.StatusBadRequest)
			}
		case "/download":
			downloads.Add(1)
		default:
			t.Errorf("unexpected tracker path: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer tracker.Close()

	def, err := ParseDefinition([]byte(fmt.Sprintf(`
id: ncore
links: [%s]
login:
  method: post
  path: login.php
search:
  path: torrents.php
  rows: li
  fields:
    title: a
    details: {selector: a, attribute: href}
`, tracker.URL)))
	if err != nil {
		t.Fatal(err)
	}
	engine, err := NewEngine(def, nil)
	if err != nil {
		t.Fatal(err)
	}
	results, err := engine.Search(t.Context(), SearchQuery{})
	if err != nil || len(results) != 3 || results[0].NFOTorrentID != "12" ||
		results[1].NFOTorrentID != "" || results[2].NFOTorrentID != "" || lookups.Load() != 0 {
		t.Fatalf("search results=%+v, error=%v, NFO lookups=%d", results, err, lookups.Load())
	}
	text, err := engine.FetchNCoreNFO(t.Context(), results[0].NFOTorrentID)
	if err != nil || text != "Audio: English\nSubtitles: Hungarian & English" {
		t.Fatalf("NFO text=%q, error=%v", text, err)
	}
	if logins.Load() != 2 || lookups.Load() != 2 {
		t.Fatalf("want one metadata retry after re-login, got %d logins, %d lookups", logins.Load(), lookups.Load())
	}
	if _, err := engine.FetchNCoreNFO(t.Context(), "13"); !errors.Is(err, ErrNFOUnavailable) {
		t.Fatalf("missing NFO error=%v", err)
	}
	if _, err := engine.FetchNCoreNFO(t.Context(), "14"); err == nil || downloads.Load() != 0 {
		t.Fatalf("metadata followed a download redirect: error=%v, downloads=%d", err, downloads.Load())
	}
	if _, err := engine.FetchNCoreNFO(t.Context(), "15"); err == nil {
		t.Fatal("oversized NFO response accepted")
	}
}
