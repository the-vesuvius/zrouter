package naive

import (
	"context"
	"net/http"
	"strings"
)

type ctxKey struct{}

type route struct {
	method   string
	segments []string
	h        http.HandlerFunc
}

type Router struct {
	routes []route
}

func (r *Router) Handle(method, pattern string, h http.HandlerFunc) {
	r.routes = append(r.routes, route{method, strings.Split(strings.Trim(pattern, "/"), "/"), h})
}

func Param(req *http.Request, name string) string {
	m, _ := req.Context().Value(ctxKey{}).(map[string]string)
	return m[name]
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	parts := strings.Split(strings.Trim(req.URL.Path, "/"), "/")
	for _, rt := range r.routes {
		if rt.method != req.Method || len(rt.segments) != len(parts) {
			continue
		}

		params := map[string]string{}
		ok := true
		for i, seg := range rt.segments {
			if strings.HasPrefix(seg, ":") {
				params[seg[1:]] = parts[i]
			} else if seg != parts[i] {
				ok = false
				break
			}
		}

		if ok {
			ctx := context.WithValue(req.Context(), ctxKey{}, params)
			rt.h(w, req.WithContext(ctx))
			return
		}
	}
	http.NotFound(w, req)
}
