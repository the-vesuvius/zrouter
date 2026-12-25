package naive

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type nopWriter struct{ h http.Header }

func (w *nopWriter) Header() http.Header         { return w.h }
func (w *nopWriter) Write(b []byte) (int, error) { return len(b), nil }
func (w *nopWriter) WriteHeader(int)             {}

func bench(b *testing.B, h http.Handler, path string) {
	w := &nopWriter{h: http.Header{}}
	req := httptest.NewRequest("GET", path, nil)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		h.ServeHTTP(w, req)
	}
}

func nv() *Router {
	r := &Router{}
	f := func(http.ResponseWriter, *http.Request) {}
	r.Handle("GET", "/users", f)
	r.Handle("GET", "/users/:id", f)
	r.Handle("GET", "/users/:id/posts/:post", f)
	return r
}

func BenchmarkNaive_Static(b *testing.B) { bench(b, nv(), "/users") }
func BenchmarkNaive_Params(b *testing.B) { bench(b, nv(), "/users/7/posts/9") }
