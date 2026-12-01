package video

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"media-dedupe/internal/updatecore"
)

var (
	toolsMu       sync.RWMutex
	customFFmpeg  string
	customFFprobe string
)

// ConfigureTools records explicit executable paths; empty values use PATH.
func ConfigureTools(ffmpegPath, ffprobePath string) {
	toolsMu.Lock()
	customFFmpeg = expandPath(ffmpegPath)
	customFFprobe = expandPath(ffprobePath)
	toolsMu.Unlock()
}

// Tools returns resolved absolute paths for ffmpeg and ffprobe (empty if missing).
func Tools() (ffmpeg, ffprobe string) {
	ffOverride, fpOverride := customOverrides()
	ffmpeg = resolveTool("ffmpeg", ffOverride)
	ffprobe = resolveTool("ffprobe", fpOverride)

	return ffmpeg, ffprobe
}

// Available reports whether both ffmpeg and ffprobe can be resolved.
func Available() (ffmpeg, ffprobe bool) {
	f, p := Tools()
	return f != "", p != ""
}

func customOverrides() (ffmpeg, ffprobe string) {
	toolsMu.RLock()
	defer toolsMu.RUnlock()
	return customFFmpeg, customFFprobe
}

func ffmpegBin() string {
	if p, _ := customOverrides(); p != "" {
		return p
	}
	if p, _ := Tools(); p != "" {
		return p
	}
	return "ffmpeg"
}

func ffprobeBin() string {
	if _, p := customOverrides(); p != "" {
		return p
	}
	if _, p := Tools(); p != "" {
		return p
	}
	return "ffprobe"
}

func resolveTool(name, override string) string {
	p, _ := updatecore.ResolveTool(name, override)
	return p
}

func exeName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func expandPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	p = os.ExpandEnv(p)
	if strings.HasPrefix(p, "~") {
		if home, err := os.UserHomeDir(); err == nil {
			if p == "~" {
				p = home
			} else if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
				p = filepath.Join(home, p[2:])
			}
		}
	}
	return p
}
