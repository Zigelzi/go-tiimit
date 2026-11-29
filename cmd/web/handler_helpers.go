package main

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/Zigelzi/go-tiimit/cmd/web/components"
	"github.com/Zigelzi/go-tiimit/cmd/web/view"
	"github.com/a-h/templ"
)

// renderError leaves the page as it is and shows msg in the red banner at the
// top. The messages are in messages.go.
func renderError(w http.ResponseWriter, r *http.Request, msg view.ErrorMessage) {
	w.Header().Set("HX-Reswap", "none")
	components.ErrorBanner(msg).Render(r.Context(), w)
}

func renderOK(w http.ResponseWriter, r *http.Request, component templ.Component) {
	component.Render(r.Context(), w)
	components.ErrorBanner(view.ErrorMessage{}).Render(r.Context(), w)
}

// renderWholePage replies to an htmx request with page in place of the whole
// current page, and puts path in the address bar. Coming from the refusal
// page, path replaces it in the browser's history instead of adding to it,
// so going back skips a page that only leads Home.
func renderWholePage(w http.ResponseWriter, r *http.Request, path string, page templ.Component) {
	w.Header().Set("HX-Retarget", "body")
	w.Header().Set("HX-Reswap", "innerHTML")
	if current, err := url.Parse(r.Header.Get("HX-Current-URL")); err == nil && current.Path == importRefusalPath {
		w.Header().Set("HX-Replace-Url", path)
	} else {
		w.Header().Set("HX-Push-Url", path)
	}
	page.Render(r.Context(), w)
}

func isNumeric(s string) bool {
	_, err := strconv.ParseInt(s, 10, 64)
	return err == nil
}
