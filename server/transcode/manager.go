package main

import (
	"fmt"
	"sync"
	"time"
)

type manager struct {
	mu      sync.Mutex
	workers map[string]*ffmpegWorker
	outDir  string
}

func newManager(outDir string) *manager {
	return &manager{
		workers: make(map[string]*ffmpegWorker),
		outDir:  outDir,
	}
}

func (m *manager) start(streamKey, sourceURL string) error {
	m.mu.Lock()
	if _, ok := m.workers[streamKey]; ok {
		m.mu.Unlock()
		return nil
	}
	m.mu.Unlock()

	// Give ingest a moment to register the publisher before FFmpeg plays the stream.
	time.Sleep(500 * time.Millisecond)

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.workers[streamKey]; ok {
		return nil
	}

	worker := newFFmpegWorker(streamKey, sourceURL, m.outDir)
	if err := worker.start(); err != nil {
		return fmt.Errorf("start ffmpeg: %w", err)
	}

	m.workers[streamKey] = worker
	return nil
}

func (m *manager) stop(streamKey string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if worker, ok := m.workers[streamKey]; ok {
		worker.stop()
		delete(m.workers, streamKey)
	}
}
