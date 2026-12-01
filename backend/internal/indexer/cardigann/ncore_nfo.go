package cardigann

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

const NCoreDefinitionID = "ncore"

var (
	ErrNFOUnavailable = errors.New("release NFO unavailable")
	errNFOSession     = errors.New("NFO request requires login")
	ncoreTorrentID    = regexp.MustCompile(`^[1-9][0-9]{0,18}$`)
)

func ValidNCoreTorrentID(id string) bool {
	return ncoreTorrentID.MatchString(id)
}

func (e *Engine) ncoreTorrentID(details string) string {
	page, err := url.Parse(details)
	if err != nil || page.User != nil {
		return ""
	}
	expected, err := url.Parse(e.resolveURL("torrents.php"))
	if err != nil || page.Scheme != expected.Scheme || page.Host != expected.Host || page.Path != expected.Path {
		return ""
	}
	query, err := url.ParseQuery(page.RawQuery)
	ids := query["id"]
	if err != nil || query.Get("action") != "details" || len(ids) != 1 || !ValidNCoreTorrentID(ids[0]) {
		return ""
	}
	return ids[0]
}

// FetchNCoreNFO uses the same session as search. A login redirect invalidates
// that session; retry the metadata request once after reauthenticating.
func (e *Engine) FetchNCoreNFO(ctx context.Context, torrentID string) (string, error) {
	if e.def.ID != NCoreDefinitionID || !ValidNCoreTorrentID(torrentID) {
		return "", ErrNFOUnavailable
	}
	for range 2 {
		if !e.loggedIn {
			if err := e.Login(ctx); err != nil {
				// Login errors can contain tracker response text.
				return "", errors.New("nCore login failed")
			}
		}
		text, err := e.fetchNCoreNFO(ctx, torrentID)
		if !errors.Is(err, errNFOSession) {
			return text, err
		}
		e.loggedIn = false
	}
	return "", errNFOSession
}

func (e *Engine) fetchNCoreNFO(ctx context.Context, torrentID string) (string, error) {
	query := url.Values{"action": {"nfo"}, "details": {"1"}, "id": {torrentID}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.resolveURL("ajax.php")+"?"+query.Encode(), nil)
	if err != nil {
		return "", redactURLError(err)
	}
	// Keep the authenticated cookie jar and transport. Metadata requests must
	// never follow links or redirects to an actual download or another host.
	client := *e.httpClient
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return "", redactURLError(err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound, http.StatusNoContent:
		return "", ErrNFOUnavailable
	case http.StatusUnauthorized:
		return "", errNFOSession
	default:
		if resp.StatusCode >= 300 && resp.StatusCode < 400 {
			if location, err := resp.Location(); err == nil && location.Host == req.URL.Host &&
				location.Scheme == req.URL.Scheme && strings.HasSuffix(location.Path, "/login.php") {
				return "", errNFOSession
			}
		}
		return "", fmt.Errorf("nCore NFO request returned status %d", resp.StatusCode)
	}

	const maxNFOResponse = 512 << 10
	body, err := e.readBody(io.LimitReader(resp.Body, maxNFOResponse+1))
	if err != nil {
		return "", err
	}
	if len(body) > maxNFOResponse {
		return "", errors.New("nCore NFO response too large")
	}
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	pre := doc.Find("pre").First()
	if pre.Length() == 0 {
		return "", ErrNFOUnavailable
	}
	// Preserve newlines from both the NFO and HTML line breaks, and ignore
	// provider markup, including scripts nested in the pre block.
	var text strings.Builder
	writeNFOText(&text, pre.Get(0))
	nfo := text.String()
	if strings.TrimSpace(nfo) == "" {
		return "", ErrNFOUnavailable
	}
	return nfo, nil
}

func writeNFOText(text *strings.Builder, node *html.Node) {
	switch {
	case node.Type == html.TextNode:
		text.WriteString(node.Data)
	case node.Type == html.ElementNode && (node.Data == "script" || node.Data == "style"):
	case node.Type == html.ElementNode && node.Data == "br":
		text.WriteByte('\n')
	default:
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			writeNFOText(text, child)
		}
	}
}
