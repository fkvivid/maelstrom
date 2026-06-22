package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type startRequest struct {
	StreamKey string `json:"stream_key"`
	SourceURL string `json:"source_url"`
}

type stopRequest struct {
	StreamKey string `json:"stream_key"`
}

func main() {
	cfg := loadConfig()
	mgr := newManager(cfg.OutDir)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("POST /streams/start", func(w http.ResponseWriter, r *http.Request) {
		var req startRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.StreamKey == "" || req.SourceURL == "" {
			http.Error(w, "stream_key and source_url required", http.StatusBadRequest)
			return
		}
		if err := mgr.start(req.StreamKey, req.SourceURL); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})

	mux.HandleFunc("POST /streams/stop", func(w http.ResponseWriter, r *http.Request) {
		var req stopRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mgr.stop(req.StreamKey)
		w.WriteHeader(http.StatusOK)
	})

	log.Printf("transcode listening on %s, output=%s", cfg.Addr, cfg.OutDir)
	log.Fatal(http.ListenAndServe(cfg.Addr, mux))
}
