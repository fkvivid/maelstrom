package main

import "os"

type config struct {
	Addr   string
	OutDir string
}

func loadConfig() config {
	return config{
		Addr:   env("TRANSCODE_ADDR", ":8081"),
		OutDir: env("HLS_OUTPUT_DIR", "../data/hls"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
