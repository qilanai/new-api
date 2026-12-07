package router

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"

	"github.com/QuantumNous/new-api/ext/controller/apps"
	"github.com/gin-gonic/gin"
)

// Sites owns its Next.js document, Puck editor, and site-management APIs under
// /apps/sites. Only this fixed deployment target is proxied; a browser cannot
// choose an upstream or inject forwarding headers.
func registerSitesDocument(router *gin.Engine) {
	target, err := url.Parse(os.Getenv("EXT_SITES_UPSTREAM_URL"))
	configured := err == nil && apps.IsValidUpstreamURL(target)
	handler := func(c *gin.Context) {
		if !configured {
			c.Header("Cache-Control", "no-store")
			c.String(http.StatusServiceUnavailable, "Website Builder is not configured. Set EXT_SITES_UPSTREAM_URL to the sites service.")
			return
		}
		proxy := &httputil.ReverseProxy{
			Rewrite: func(r *httputil.ProxyRequest) {
				r.Out.URL.RawPath = ""
				r.SetURL(target)
				r.Out.Host = r.In.Host
				r.SetXForwarded()
			},
			ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
				w.Header().Set("Cache-Control", "no-store")
				http.Error(w, "Website Builder is temporarily unavailable", http.StatusBadGateway)
			},
		}
		proxy.ServeHTTP(c.Writer, c.Request)
	}
	methods := []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	// Next.js canonicalizes trailing slashes away (/apps/sites/ -> 308 /apps/sites),
	// so proxy both exact /apps/sites and /apps/sites/*path directly without redirecting
	// /apps/sites to /apps/sites/ (which would otherwise form a 307 <-> 308 loop).
	router.Match(methods, "/apps/sites", handler)
	router.Match(methods, "/apps/sites/*path", handler)
}
