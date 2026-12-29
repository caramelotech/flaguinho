package dashboard

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

// distFiles traz o build de web/ (make web). Sem o build há só o .gitkeep, e o
// "all:" é o que faz o embed aceitar um arquivo que começa com ponto.
//
//go:embed all:dist
var distFiles embed.FS

const (
	indexFile     = "index.html"
	assetsPrefix  = "assets/"
	flagsPrefix   = "flags/"
	cacheForever  = "public, max-age=31536000, immutable"
	cacheRecheck  = "no-cache"
	notBuiltError = `dashboard not built: run "make web" and rebuild the server`
)

type Handler struct {
	routes map[string]func(w http.ResponseWriter, r *http.Request)
	dist   fs.FS
	index  []byte
}

func NewDashboardHandler() *Handler {
	dist, err := fs.Sub(distFiles, "dist")
	if err != nil {
		panic(err)
	}

	return newHandler(dist)
}

// newHandler recebe os arquivos para o teste não depender do build do Node.
func newHandler(dist fs.FS) *Handler {
	handler := new(Handler)
	handler.dist = dist
	// Sem index.html, index fica vazio e serve responde 503.
	handler.index, _ = fs.ReadFile(dist, indexFile)
	handler.routes = map[string]func(w http.ResponseWriter, r *http.Request){
		"GET /dashboard": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/dashboard/", http.StatusMovedPermanently)
		},
		"GET /dashboard/{file...}": handler.serve,
	}

	return handler
}

func (h *Handler) GetRoutes() map[string]func(w http.ResponseWriter, r *http.Request) {
	return h.routes
}

// serve é público: a tela não contém dados, e cada rota da API confere o acesso.
func (h *Handler) serve(w http.ResponseWriter, r *http.Request) {
	file := r.PathValue("file")
	switch {
	case len(h.index) == 0:
		http.Error(w, notBuiltError, http.StatusServiceUnavailable)
	case file != indexFile && h.isFile(file):
		w.Header().Set("Cache-Control", cacheControl(file))
		http.ServeFileFS(w, r, h.dist, file)
	case file != indexFile && looksLikeFile(file):
		http.NotFound(w, r)
	default:
		h.serveIndex(w)
	}
}

func (h *Handler) isFile(file string) bool {
	info, err := fs.Stat(h.dist, file)
	return err == nil && !info.IsDir()
}

// looksLikeFile separa um arquivo que não existe de uma rota da tela. O nome da
// flag vem no fim de flags/{project}/{flag}, e a API aceita nome com ponto.
func looksLikeFile(file string) bool {
	if strings.HasPrefix(file, flagsPrefix) {
		return false
	}
	lastSegment := file[strings.LastIndex(file, "/")+1:]
	return strings.HasPrefix(file, assetsPrefix) || strings.Contains(lastSegment, ".")
}

func cacheControl(file string) string {
	if strings.HasPrefix(file, assetsPrefix) {
		return cacheForever
	}
	return cacheRecheck
}

func (h *Handler) serveIndex(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", cacheRecheck)
	w.Write(h.index)
}
