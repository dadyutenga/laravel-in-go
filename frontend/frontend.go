// Package frontend builds links into the client application that uses this
// API, so the links in emails and redirects open the client's screens.
package frontend

import (
	"fmt"
	"net/url"
	"strings"
)

type App struct {
	URL string
}

// Link returns the client's URL for path, with query appended.
func (a App) Link(path string, query url.Values) string {
	link := strings.TrimRight(a.URL, "/") + path
	if len(query) > 0 {
		link += "?" + query.Encode()
	}

	return link
}

// Mirror turns a link to an /api route into a link to the client's screen at
// the same path, so https://api.test/api/reset-password/abc?email=x becomes
// https://app.test/reset-password/abc?email=x. The client then calls the API
// path with the query string unchanged, which keeps signed links valid.
func (a App) Mirror(apiLink string) (string, error) {
	link, err := url.Parse(apiLink)
	if err != nil {
		return "", err
	}

	path, ok := strings.CutPrefix(link.EscapedPath(), "/api/")
	if !ok {
		return "", fmt.Errorf("frontend: %q is not a link to an /api route", apiLink)
	}

	mirrored := strings.TrimRight(a.URL, "/") + "/" + path
	if link.RawQuery != "" {
		mirrored += "?" + link.RawQuery
	}

	return mirrored, nil
}
