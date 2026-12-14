package main

import (
	"embed"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"dfworldgen-catalog/state"
	"dfworldgen-catalog/worlds"
)

//go:embed webui
var webui embed.FS

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func handler(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/", "/list":
		handleList(w, r)
	case "/ui":
		serveAsset(w, "webui/index.html", "text/html; charset=utf-8")
	case "/main.css":
		serveAsset(w, "webui/main.css", "text/css; charset=utf-8")
	case "/main.js":
		serveAsset(w, "webui/main.js", "text/javascript; charset=utf-8")
	case "/node_modules/jquery/dist/jquery.min.js":
		serveAsset(w, "webui/node_modules/jquery/dist/jquery.min.js", "text/javascript; charset=utf-8")
	case "/world":
		handleWorld(w, r)
	case "/map":
		handleMap(w, r)
	case "/save":
		handleSave(w, r)
	case "/select":
		handleSelect(w, r)
	case "/delete":
		handleDelete(w, r)
	case "/healthz":
		writeJSON(w, map[string]bool{"ok": true})
	default:
		writeError(w, http.StatusNotFound, "not found")
	}
}

func serveAsset(w http.ResponseWriter, name, contentType string) {
	data, err := webui.ReadFile(name)
	if err != nil {
		writeError(w, http.StatusNotFound, name+" is not bundled (run npm ci in api/webui and rebuild)")
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Write(data)
}

func handleList(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" && strings.Contains(r.Header.Get("Accept"), "text/html") {
		serveAsset(w, "webui/index.html", "text/html; charset=utf-8")
		return
	}
	list, err := worlds.List()
	if err != nil {
		log.Printf("list: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to read the world pool")
		return
	}
	writeJSON(w, map[string]interface{}{"worlds": list})
}

func worldFromQuery(w http.ResponseWriter, r *http.Request, notFound string) (slug, wd string, ok bool) {
	slug = r.URL.Query().Get("slug")
	if slug == "" {
		writeError(w, http.StatusBadRequest, "missing ?slug=<slug>-<seed>")
		return "", "", false
	}
	if !worlds.ValidName(slug) {
		writeError(w, http.StatusBadRequest, "invalid slug")
		return "", "", false
	}
	wd, ok = worlds.Resolve(slug)
	if !ok {
		writeError(w, http.StatusNotFound, notFound)
		return "", "", false
	}
	return slug, wd, true
}

func handleWorld(w http.ResponseWriter, r *http.Request) {
	_, wd, ok := worldFromQuery(w, r, "world not found")
	if !ok {
		return
	}
	data, err := worlds.Catalog(wd)
	if err != nil {
		writeError(w, http.StatusNotFound, "world not found")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func handleMap(w http.ResponseWriter, r *http.Request) {
	_, wd, ok := worldFromQuery(w, r, "world map not found")
	if !ok {
		return
	}
	p, ct, ok := worlds.MapFile(wd)
	if !ok {
		writeError(w, http.StatusNotFound, "world map not found")
		return
	}
	w.Header().Set("Content-Type", ct)
	http.ServeFile(w, r, p)
}

func handleSave(w http.ResponseWriter, r *http.Request) {
	slug, wd, ok := worldFromQuery(w, r, "save not found")
	if !ok {
		return
	}
	p, ok := worlds.SaveFile(wd)
	if !ok {
		writeError(w, http.StatusNotFound, "save not found")
		return
	}
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+slug+`-save.tar.gz"`)
	http.ServeFile(w, r, p)
}

func handleSelect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "use POST")
		return
	}
	slug := r.URL.Query().Get("slug")
	if _, ok := worlds.Resolve(slug); !ok {
		writeError(w, http.StatusNotFound, "unknown world (no catalog.json for that slug)")
		return
	}
	if err := state.SelectWorld(slug); err != nil {
		log.Printf("select %s: %v", slug, err)
		writeError(w, http.StatusBadGateway, "failed to record selection")
		return
	}
	writeJSON(w, map[string]string{"selected_world": slug})
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "use POST")
		return
	}
	slug := r.URL.Query().Get("slug")
	wd, ok := worlds.Resolve(slug)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown world")
		return
	}
	if err := worlds.Delete(wd); err != nil {
		log.Printf("delete %s: %v", slug, err)
		writeError(w, http.StatusInternalServerError, "failed to delete")
		return
	}
	writeJSON(w, map[string]string{"deleted": slug})
}

func main() {
	addr := os.Getenv("LISTEN")
	if addr == "" {
		addr = ":8080"
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           http.HandlerFunc(handler),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}
