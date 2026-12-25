package zrouter

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

type nopWriter struct{ h http.Header }

func (w *nopWriter) Header() http.Header         { return w.h }
func (w *nopWriter) Write(b []byte) (int, error) { return len(b), nil }
func (w *nopWriter) WriteHeader(int)             {}

func newTestRouter() *Router {
	r := New()
	write := func(s string) Handle {
		return func(w http.ResponseWriter, _ *http.Request, _ Params) { io.WriteString(w, s) }
	}
	r.GET("/", write("root"))
	r.GET("/users", write("users"))
	r.GET("/users/new", write("new"))
	r.GET("/users/:id", func(w http.ResponseWriter, _ *http.Request, ps Params) {
		io.WriteString(w, "user "+ps.ByName("id"))
	})
	r.GET("/users/:id/posts/:post", func(w http.ResponseWriter, _ *http.Request, ps Params) {
		io.WriteString(w, "post "+ps.ByName("id")+"/"+ps.ByName("post"))
	})
	r.GET("/uploads", write("uploads"))
	r.GET("/static/*filepath", func(w http.ResponseWriter, _ *http.Request, ps Params) {
		io.WriteString(w, "static "+ps.ByName("filepath"))
	})
	r.POST("/users", write("create"))
	return r
}

func TestRoutes(t *testing.T) {
	r := newTestRouter() // registers the routes in each case below
	cases := []struct {
		method, path, want string
		code               int
	}{
		{"GET", "/", "root", 200},
		{"GET", "/users", "users", 200},
		{"GET", "/users/new", "new", 200},            // static beats param
		{"GET", "/users/42", "user 42", 200},         // param
		{"GET", "/users/newbie", "user newbie", 200}, // backtracks out of static "new"
		{"GET", "/users/7/posts/9", "post 7/9", 200},
		{"GET", "/uploads", "uploads", 200}, // split of "/users" -> "/u"+"sers"
		{"GET", "/static/css/app.css", "static css/app.css", 200},
		{"GET", "/static/", "static ", 200},
		{"POST", "/users", "create", 200},
		{"GET", "/users/", "", 404}, // empty segment never matches :id
		{"GET", "/nope", "", 404},
		{"DELETE", "/users", "", 405},
	}
	for _, c := range cases {
		req := httptest.NewRequest(c.method, c.path, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != c.code {
			t.Errorf("%s %s: status = %d, want %d", c.method, c.path, rec.Code, c.code)
		}
		if c.want != "" && rec.Body.String() != c.want {
			t.Errorf("%s %s: body = %q, want %q", c.method, c.path, rec.Body.String(), c.want)
		}
	}
}

func bench(b *testing.B, h http.Handler, path string) {
	w := &nopWriter{h: http.Header{}}
	req := httptest.NewRequest("GET", path, nil)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		h.ServeHTTP(w, req)
	}
}

func zr() *Router {
	r := New()
	f := func(http.ResponseWriter, *http.Request, Params) {}
	r.GET("/users", f)
	r.GET("/users/:id", f)
	r.GET("/users/:id/posts/:post", f)
	r.GET("/static/*filepath", f)
	return r
}

func BenchmarkZero_Static(b *testing.B)   { bench(b, zr(), "/users") }
func BenchmarkZero_Param(b *testing.B)    { bench(b, zr(), "/users/7") }
func BenchmarkZero_Params(b *testing.B)   { bench(b, zr(), "/users/7/posts/9") }
func BenchmarkZero_CatchAll(b *testing.B) { bench(b, zr(), "/static/css/app.css") }

func TestZeroAllocs(t *testing.T) {
	r := New()
	r.GET("/users/:id/posts/:post", func(http.ResponseWriter, *http.Request, Params) {})
	r.GET("/static/*filepath", func(http.ResponseWriter, *http.Request, Params) {})
	w := &nopWriter{h: http.Header{}}
	for _, p := range []string{"/users/7/posts/9", "/static/css/app.css"} {
		req := httptest.NewRequest("GET", p, nil)
		if n := testing.AllocsPerRun(1000, func() { r.ServeHTTP(w, req) }); n != 0 {
			t.Errorf("%s: %v allocs/op, want 0", p, n)
		}
	}
}
