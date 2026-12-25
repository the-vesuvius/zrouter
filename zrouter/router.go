package zrouter

import (
	"net/http"
	"strings"
	"sync"
)

type Param struct{ Key, Value string }

type Params []Param

func (ps Params) ByName(name string) string {
	for _, p := range ps {
		if p.Key == name {
			return p.Value
		}
	}
	return ""
}

type Handle func(http.ResponseWriter, *http.Request, Params)

type Router struct {
	trees     []methodTree // ~5 methods: a linear scan, no map hashing
	maxParams int
	pool      sync.Pool // holds *Params; a pointer, so Put doesn't allocate
	NotFound  http.Handler
}

func New() *Router {
	r := &Router{}
	r.pool.New = func() any {
		ps := make(Params, 0, r.maxParams)
		return &ps
	}
	return r
}

func (r *Router) getParams() *Params {
	ps := r.pool.Get().(*Params)
	*ps = (*ps)[:0] // reuse the backing array, drop old contents
	return ps
}

type methodTree struct {
	method string
	root   *node
}

func (r *Router) root(method string) *node {
	for i := range r.trees {
		if r.trees[i].method == method {
			return r.trees[i].root
		}
	}

	return nil
}

// Handle registers h for method and path. Not safe to call concurrently with ServeHTTP.
func (r *Router) Handle(method, path string, h Handle) {
	if path == "" || path[0] != '/' {
		panic("zrouter: path must begin with '/':" + path)
	}
	root := r.root(method)
	if root == nil {
		root = &node{}
		r.trees = append(r.trees, methodTree{method, root})
	}
	root.add(path, h)
	// size the pool's slices for the route with the most params
	if n := strings.Count(path, ":") + strings.Count(path, "*"); n > r.maxParams {
		r.maxParams = n
	}
}

func (r *Router) GET(path string, h Handle)    { r.Handle(http.MethodGet, path, h) }
func (r *Router) POST(path string, h Handle)   { r.Handle(http.MethodPost, path, h) }
func (r *Router) PUT(path string, h Handle)    { r.Handle(http.MethodPut, path, h) }
func (r *Router) DELETE(path string, h Handle) { r.Handle(http.MethodDelete, path, h) }

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Path
	if root := r.root(req.Method); root != nil {
		ps := r.getParams()
		if h := root.lookup(path, ps); h != nil {
			h(w, req, *ps)
			r.pool.Put(ps)
			return
		}
		r.pool.Put(ps)
	}

	// Cold path from here on: allocating is fine.
	var allow []string
	for _, t := range r.trees {
		if t.method == req.Method {
			continue
		}
		ps := r.getParams()
		if t.root.lookup(path, ps) != nil {
			allow = append(allow, t.method)
		}
		r.pool.Put(ps)
	}
	if len(allow) > 0 {
		w.Header().Set("Allow", strings.Join(allow, ", "))
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	if r.NotFound != nil {
		r.NotFound.ServeHTTP(w, req)
		return
	}
	http.NotFound(w, req)
}
