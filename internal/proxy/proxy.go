package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/AugustinMoquin/api-gateway/internal/config"
)

// Router matches request paths against configured prefixes and forwards them
// to the matching upstream.
type Router struct {
	routes []route
}

type route struct {
	prefix string
	proxy  *httputil.ReverseProxy
}

func New(routes []config.Route) (*Router, error) {
	r := &Router{}
	for _, rt := range routes {
		target, err := url.Parse(rt.Upstream)
		if err != nil {
			return nil, err
		}

		prefix := rt.Prefix
		rp := httputil.NewSingleHostReverseProxy(target)
		rp.Director = func(req *http.Request) {
			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.Host = target.Host
			trimmed := strings.TrimPrefix(req.URL.Path, prefix)
			req.URL.Path = "/" + strings.TrimPrefix(trimmed, "/")
		}
		r.routes = append(r.routes, route{prefix: prefix, proxy: rp})
	}
	return r, nil
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	for _, rt := range r.routes {
		if strings.HasPrefix(req.URL.Path, rt.prefix) {
			rt.proxy.ServeHTTP(w, req)
			return
		}
	}
	http.NotFound(w, req)
}
