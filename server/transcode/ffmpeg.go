package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

const (
	hlsSegmentSeconds = "1"
	hlsInitSeconds    = "0.5"
	// Small sliding window — live only, no DVR.
	hlsPlaylistSize = "3"
	// 15 frames @ 30 fps ≈ 0.5 s GOP for faster keyframes.
	gopFrames = "15"
)

var renditionStreamDirs = []string{
	"stream_0", "stream_1", "stream_2", "stream_3",
}

type ffmpegWorker struct {
	streamKey string
	sourceURL string
	outDir    string
	cmd       *exec.Cmd
	mu        sync.Mutex
}

func newFFmpegWorker(streamKey, sourceURL, outDir string) *ffmpegWorker {
	return &ffmpegWorker{
		streamKey: streamKey,
		sourceURL: sourceURL,
		outDir:    outDir,
	}
}

func (w *ffmpegWorker) start() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if err := os.MkdirAll(w.outDir, 0o755); err != nil {
		return err
	}

	for _, sub := range renditionStreamDirs {
		if err := os.MkdirAll(filepath.Join(w.outDir, sub), 0o755); err != nil {
			return err
		}
	}

	w.cmd = exec.Command("ffmpeg", abrArgs(w.sourceURL, w.outDir)...)
	w.cmd.Stdout = os.Stdout
	w.cmd.Stderr = os.Stderr

	log.Printf("starting ffmpeg for stream %s from %s", w.streamKey, w.sourceURL)
	if err := w.cmd.Start(); err != nil {
		return err
	}

	go w.wait()
	return nil
}

func (w *ffmpegWorker) wait() {
	err := w.cmd.Wait()
	if err != nil {
		log.Printf("ffmpeg exited for stream %s: %v", w.streamKey, err)
	}
}

func (w *ffmpegWorker) stop() {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.cmd == nil || w.cmd.Process == nil {
		return
	}

	_ = w.cmd.Process.Kill()
	_, _ = w.cmd.Process.Wait()
	w.cmd = nil
	log.Printf("stopped ffmpeg for stream %s", w.streamKey)
}

func abrArgs(inputURL, outDir string) []string {
	return []string{
		"-hide_banner",
		"-loglevel", "info",
		"-fflags", "+nobuffer+genpts+discardcorrupt",
		"-flags", "low_delay",
		"-probesize", "32",
		"-analyzeduration", "0",
		"-rw_timeout", "10000000",
		"-rtmp_live", "live",
		"-i", inputURL,

		"-filter_complex",
		"[0:v]split=4[v1][v2][v3][v4];" +
			"[v1]scale=1920:1080:force_original_aspect_ratio=decrease,pad=1920:1080:(ow-iw)/2:(oh-ih)/2[v1080];" +
			"[v2]scale=1280:720:force_original_aspect_ratio=decrease,pad=1280:720:(ow-iw)/2:(oh-ih)/2[v720];" +
			"[v3]scale=854:480:force_original_aspect_ratio=decrease,pad=854:480:(ow-iw)/2:(oh-ih)/2[v480];" +
			"[v4]scale=640:360:force_original_aspect_ratio=decrease,pad=640:360:(ow-iw)/2:(oh-ih)/2[v360];" +
			"[0:a]asplit=4[a1][a2][a3][a4]",

		"-map", "[v1080]", "-map", "[a1]",
		"-map", "[v720]", "-map", "[a2]",
		"-map", "[v480]", "-map", "[a3]",
		"-map", "[v360]", "-map", "[a4]",

		"-c:v:0", "libx264", "-profile:v:0", "high", "-b:v:0", "6000k", "-maxrate:0", "6600k", "-bufsize:0", "6600k",
		"-c:v:1", "libx264", "-profile:v:1", "main", "-b:v:1", "3000k", "-maxrate:1", "3300k", "-bufsize:1", "3300k",
		"-c:v:2", "libx264", "-profile:v:2", "main", "-b:v:2", "1500k", "-maxrate:2", "1650k", "-bufsize:2", "1650k",
		"-c:v:3", "libx264", "-profile:v:3", "baseline", "-b:v:3", "800k", "-maxrate:3", "900k", "-bufsize:3", "900k",

		"-preset:v", "veryfast",
		"-tune:v", "zerolatency",
		"-g:v", gopFrames,
		"-keyint_min:v", gopFrames,
		"-sc_threshold:v", "0",
		"-bf:v", "0",

		"-c:a", "aac", "-ac", "2", "-ar", "48000", "-b:a", "128k",

		"-f", "hls",
		"-hls_time", hlsSegmentSeconds,
		"-hls_init_time", hlsInitSeconds,
		"-hls_list_size", hlsPlaylistSize,
		"-hls_flags", "independent_segments+delete_segments+append_list+program_date_time+omit_endlist+split_by_time+temp_file",
		"-master_pl_name", "master.m3u8",
		"-var_stream_map", "v:0,a:0 v:1,a:1 v:2,a:2 v:3,a:3",
		"-hls_segment_filename", filepath.Join(outDir, "stream_%v", "seg_%03d.ts"),
		filepath.Join(outDir, "stream_%v", "index.m3u8"),
	}
}
