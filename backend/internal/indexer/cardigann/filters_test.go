package cardigann

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestApplyFiltersReReplaceWithNegativeLookahead(t *testing.T) {
	filters := []Filter{
		{Name: "re_replace", Args: []string{`^(xvid|dvd|dvd9|hd|xvidser|dvdser|hdser)_hun$`, "yes"}},
		{Name: "re_replace", Args: []string{`^(?!yes$).*$`, ""}},
	}

	for _, tc := range []struct {
		name, value, want string
	}{
		{name: "hungarian category", value: "hd_hun", want: "yes"},
		{name: "english category", value: "hd", want: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ApplyFilters(tc.value, filters)
			if err != nil {
				t.Fatalf("ApplyFilters returned error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestApplyFiltersRegexpLookaround(t *testing.T) {
	got, err := filterRegexp("MULTI VOSTFR", []string{`(?i)\b(MULTI(?!.*(?:FRENCH|ENGLISH)))\b`})
	if err != nil {
		t.Fatalf("filterRegexp returned error: %v", err)
	}
	if got != "MULTI" {
		t.Fatalf("got %q, want %q", got, "MULTI")
	}

	got, err = filterReReplace("5   5", []string{`(?<=\d)\s+(?=\d)`, " "})
	if err != nil {
		t.Fatalf("filterReReplace returned error: %v", err)
	}
	if got != "5 5" {
		t.Fatalf("got %q, want %q", got, "5 5")
	}
}

func TestApplyFiltersWithContextRendersArgs(t *testing.T) {
	filters := []Filter{
		{Name: "append", Args: []string{`{{ if .Result._ishun }} HUN{{ else }}{{ end }}`}},
	}
	ctx := &TemplateContext{Result: map[string]string{"_ishun": "yes"}}
	got, err := ApplyFiltersWithContext("Example Release", filters, ctx)
	if err != nil {
		t.Fatalf("ApplyFiltersWithContext returned error: %v", err)
	}
	if got != "Example Release HUN" {
		t.Fatalf("got %q, want %q", got, "Example Release HUN")
	}
}

func TestEngineSearchEvaluatesLookaheadFilterTemplates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<div class="box_torrent_all">
<div class="box_torrent">
  <div class="box_alap_img"><a href="torrents.php?tipus=hd_hun"></a></div>
  <div class="torrent_txt"><a href="torrents.php?action=details&amp;id=1" title="Hungarian Movie">Hungarian Movie</a></div>
</div>
<div class="box_torrent">
  <div class="box_alap_img"><a href="torrents.php?tipus=hd"></a></div>
  <div class="torrent_txt"><a href="torrents.php?action=details&amp;id=2" title="English Movie">English Movie</a></div>
</div>
</div>`)
	}))
	defer srv.Close()

	def, err := ParseDefinition([]byte(fmt.Sprintf(`
id: ncore
name: nCore Test
links: [%s]
search:
  path: torrents.php
  rows:
    selector: .box_torrent_all .box_torrent
  fields:
    category:
      selector: .box_alap_img > a
      attribute: href
      filters:
        - name: querystring
          args: tipus
    _ishun:
      selector: .box_alap_img > a
      attribute: href
      filters:
        - name: querystring
          args: tipus
        - name: re_replace
          args: ['^(xvid|dvd|dvd9|hd|xvidser|dvdser|hdser)_hun$', 'yes']
        - name: re_replace
          args: ['^(?!yes$).*$', '']
    title:
      selector: div[class^="torrent_txt"] > a
      attribute: title
      filters:
        - name: append
          args: "{{ if .Result._ishun }} HUN{{ else }}{{ end }}"
    details:
      selector: div[class^="torrent_txt"] > a
      attribute: href
`, srv.URL)))
	if err != nil {
		t.Fatalf("ParseDefinition failed: %v", err)
	}
	engine, err := NewEngine(def, map[string]string{})
	if err != nil {
		t.Fatalf("NewEngine failed: %v", err)
	}
	engine.loggedIn = true

	results, err := engine.Search(context.Background(), SearchQuery{Q: "test"})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2: %+v", len(results), results)
	}
	if results[0].Title != "Hungarian Movie HUN" {
		t.Errorf("first title = %q, want %q", results[0].Title, "Hungarian Movie HUN")
	}
	if results[1].Title != "English Movie" {
		t.Errorf("second title = %q, want %q", results[1].Title, "English Movie")
	}
}

func TestEngineSearchOrdersDependentFilterFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<table><tr>
<td><a class="title" href="/details?id=1">Dependent Release</a></td>
<td class="category">hd_hun</td>
</tr></table>`)
	}))
	defer srv.Close()

	def, err := ParseDefinition([]byte(fmt.Sprintf(`
id: dependency-order
name: Dependency Order Test
links: [%s]
search:
  path: search
  rows:
    selector: tr
  fields:
    title:
      selector: a.title
      filters:
        - name: append
          args: "{{ if .Result.z_hun }} HUN{{ else }}{{ end }}"
    details:
      selector: a.title
      attribute: href
    z_hun:
      selector: .category
      filters:
        - name: re_replace
          args: ['^(?:.*_)?hun$', 'yes']
        - name: re_replace
          args: ['^(?!yes$).*$', '']
`, srv.URL)))
	if err != nil {
		t.Fatalf("ParseDefinition failed: %v", err)
	}
	engine, err := NewEngine(def, map[string]string{})
	if err != nil {
		t.Fatalf("NewEngine failed: %v", err)
	}
	engine.loggedIn = true

	results, err := engine.Search(context.Background(), SearchQuery{Q: "test"})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(results) != 1 || results[0].Title != "Dependent Release HUN" {
		t.Fatalf("results = %+v, want one title %q", results, "Dependent Release HUN")
	}
}
