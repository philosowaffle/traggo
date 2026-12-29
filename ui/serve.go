package ui

import (
	"io"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

var staticFiles = []struct {
	Path        string
	ContentType string
}{
	{"favicon.ico", "image/x-icon"},
	{"favicon-16x16.png", "image/png"},
	{"favicon-32x32.png", "image/png"},
	{"favicon-192x192.png", "image/png"},
	{"favicon-256x256.png", "image/png"},
	{"favicon-512x512.png", "image/png"},
	{"maskable-icon-512x512.png", "image/png"},
	{"apple-touch-icon.png", "image/png"},
	{"manifest.json", "application/json"},
}

// Register registers the ui on the root path.
func Register(r *mux.Router) {
	r.Handle("/", serveFile("index.html", "text/html"))
	r.Handle("/index.html", serveFile("index.html", "text/html"))

	for _, file := range staticFiles {
		r.Handle("/"+file.Path, serveFile(file.Path, file.ContentType))
	}

	fileServer := http.FileServer(http.FS(buildDir))
	r.Handle("/assets/{resource}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		fileServer.ServeHTTP(w, r)
	}))
}

func serveFile(name, contentType string) http.HandlerFunc {
	file, err := buildDir.Open(name)
	if err != nil {
		if !embedded {
			return func(writer http.ResponseWriter, reg *http.Request) {
				http.NotFound(writer, reg)
			}
		}
		log.Panic().Err(err).Msgf("could not find %s", name)
	}
	defer file.Close()
	content, err := io.ReadAll(file)
	if err != nil {
		log.Panic().Err(err).Msgf("could not read %s", name)
	}

	return func(writer http.ResponseWriter, reg *http.Request) {
		writer.Header().Set("Content-Type", contentType)
		_, _ = writer.Write(content)
	}
}
