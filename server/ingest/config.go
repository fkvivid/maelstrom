package main

import "os"

type config struct {
	RTMPAddr     string
	RTMPHost     string
	HealthAddr   string
	StreamKey    string
	TranscodeURL string
}

func loadConfig() config {
	return config{
		RTMPAddr:     env("RTMP_ADDR", ":1935"),
		RTMPHost:     env("RTMP_HOST", "127.0.0.1:1935"),
		HealthAddr:   env("HEALTH_ADDR", ":9090"),
		StreamKey:    env("STREAM_KEY", "stream"),
		TranscodeURL: env("TRANSCODE_URL", "http://localhost:8081"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
