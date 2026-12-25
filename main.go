package main

import (
	"io"
	"log"
	"net/http"
	"path/filepath"
	"zero-router/zrouter"
)

func main() {
	r := zrouter.New()
	r.GET("/users/:id", func(w http.ResponseWriter, _ *http.Request, ps zrouter.Params) {
		io.WriteString(w, "user "+ps.ByName("id"))
	})
	r.GET("/static/*filepath", func(w http.ResponseWriter, req *http.Request, ps zrouter.Params) {
		http.ServeFile(w, req, filepath.Join("public", filepath.Clean("/"+ps.ByName("filepath"))))
	})
	log.Fatal(http.ListenAndServe(":8080", r))
}
