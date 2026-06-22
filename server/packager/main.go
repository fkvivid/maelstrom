package main

import (
	"log"
	"net/http"
	"strings"
)

func main() {
	cfg := loadConfig()

	fileServer := http.FileServer(http.Dir(cfg.HLSDir))
	hlsHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setHLSContentType(w, r.URL.Path)
		fileServer.ServeHTTP(w, r)
	})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.Handle("GET /live/", corsMiddleware(http.StripPrefix("/live/", hlsHandler)))

	log.Printf("packager listening on %s, serving %s", cfg.Addr, cfg.HLSDir)
	log.Fatal(http.ListenAndServe(cfg.Addr, mux))
}

func setHLSContentType(w http.ResponseWriter, path string) {
	switch {
	case strings.HasSuffix(path, ".m3u8"):
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	case strings.HasSuffix(path, ".ts"):
		w.Header().Set("Content-Type", "video/mp2t")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	case strings.HasSuffix(path, ".m4s"):
		w.Header().Set("Content-Type", "video/iso.segment")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
