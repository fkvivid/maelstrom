package main

import "os"

type config struct {
	Addr   string
	HLSDir string
}

func loadConfig() config {
	return config{
		Addr:   env("PACKAGER_ADDR", ":8080"),
		HLSDir: env("HLS_OUTPUT_DIR", "../data/hls"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
