package main

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"dfworldgencatalog/api/state"
	"dfworldgencatalog/api/worlds"
)

//go:embed webui/index.html
var webui []byte

//go:embed webui/main.css
var webuiCSS []byte

//go:embed webui/main.js
var webuiJS []byte

//go:embed webui/node_modules/jquery/dist/jquery.min.js
var jqueryJS []byte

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
		serveUI(w, r)
	case "/main.css":
		serveAsset(w, "text/css; charset=utf-8", webuiCSS)
	case "/main.js":
		serveAsset(w, "text/javascript; charset=utf-8", webuiJS)
	case "/node_modules/jquery/dist/jquery.min.js":
		serveAsset(w, "text/javascript; charset=utf-8", jqueryJS)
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
	default:
		writeError(w, http.StatusNotFound, "not found")
	}
}

func handleList(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" && strings.Contains(r.Header.Get("Accept"), "text/html") {
		serveUI(w, r)
		return
	}
	writeJSON(w, map[string]interface{}{"worlds": worlds.List()})
}

func serveAsset(w http.ResponseWriter, contentType string, data []byte) {
	w.Header().Set("Content-Type", contentType)
	w.Write(data)
}

func worldFromQuery(w http.ResponseWriter, r *http.Request, notFound string) (slug, wd string, ok bool) {
	slug = r.URL.Query().Get("slug")
	if slug == "" {
		writeError(w, http.StatusBadRequest, "missing ?slug=<slug>-<seed>")
		return "", "", false
	}
	if strings.ContainsAny(slug, "/\\.") {
		writeError(w, http.StatusBadRequest, "invalid slug")
		return "", "", false
	}
	wd, _, ok = worlds.Resolve(slug)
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
	if !worlds.ValidSlug(slug) {
		writeError(w, http.StatusNotFound, "unknown world (no catalog.json for that slug)")
		return
	}
	if err := state.SelectWorld(slug); err != nil {
		writeError(w, http.StatusBadGateway, "failed to record selection: "+err.Error())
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
	if !worlds.ValidSlug(slug) {
		writeError(w, http.StatusNotFound, "unknown world")
		return
	}
	wd, _, ok := worlds.Resolve(slug)
	if !ok {
		writeError(w, http.StatusNotFound, "world not found")
		return
	}
	if err := worlds.Delete(wd); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete: "+err.Error())
		return
	}
	writeJSON(w, map[string]string{"deleted": slug})
}

func healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]bool{"ok": true})
}

func serveUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(webui)
}

func main() {
	addr := os.Getenv("LISTEN")
	if addr == "" {
		addr = ":8080"
	}
	http.HandleFunc("/world", handler)
	http.HandleFunc("/map", handler)
	http.HandleFunc("/list", handler)
	http.HandleFunc("/", handler)
	http.HandleFunc("/healthz", healthz)
	http.ListenAndServe(addr, nil)
}
