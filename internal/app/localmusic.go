package app

import (
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/agneax/raagnix/internal/youtube"
)

const localTrackPrefix = "local:"

var localAudioExts = map[string]bool{
	".mp3":  true,
	".flac": true,
	".wav":  true,
	".ogg":  true,
	".oga":  true,
	".opus": true,
	".m4a":  true,
	".aac":  true,
	".wma":  true,
	".alac": true,
	".aiff": true,
	".aif":  true,
	".mka":  true,
	".weba": true,
}

var openableAudioExts = map[string]bool{
	".mp3":  true,
	".flac": true,
	".wav":  true,
	".ogg":  true,
	".oga":  true,
	".opus": true,
	".m4a":  true,
	".aac":  true,
	".wma":  true,
	".alac": true,
	".aiff": true,
	".aif":  true,
	".mka":  true,
	".weba": true,
	".webm": true,
	".mp4":  true,
}

var skipRootDirs = map[string]bool{
	"bin":        true,
	"boot":       true,
	"cdrom":      true,
	"dev":        true,
	"etc":        true,
	"lib":        true,
	"lib32":      true,
	"lib64":      true,
	"libx32":     true,
	"lost+found": true,
	"opt":        true,
	"proc":       true,
	"root":       true,
	"sbin":       true,
	"snap":       true,
	"sys":        true,
	"tmp":        true,
	"usr":        true,
	"var":        true,
}

var skipSubDirs = map[string]bool{
	".cache":      true,
	".cargo":      true,
	".config":     true,
	".git":        true,
	".local":      true,
	".mozilla":    true,
	".npm":        true,
	".rustup":     true,
	"__pycache__": true,
	"node_modules": true,
	"target":      true,
}

func isLocalAudioFile(path string) bool {
	return localAudioExts[strings.ToLower(filepath.Ext(path))]
}

func isOpenableAudioFile(path string) bool {
	return openableAudioExts[strings.ToLower(filepath.Ext(path))]
}

func localMusicItem(absPath string) youtube.MusicItem {
	base := filepath.Base(absPath)
	title := strings.TrimSuffix(base, filepath.Ext(base))
	folder := filepath.Base(filepath.Dir(absPath))
	sub := "Local"
	if folder != "" && folder != "." && folder != "/" {
		sub = folder + " · Local"
	}
	return youtube.MusicItem{
		VideoID:  localTrackPrefix + absPath,
		Title:    title,
		Subtitle: sub,
		Kind:     youtube.KindTrack,
	}
}

func scanLocalDriveMusic() []youtube.MusicItem {
	var roots []string
	if entries, err := os.ReadDir("/"); err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			name := e.Name()
			if skipRootDirs[name] {
				continue
			}
			if name == "run" {
				mediaRun := "/run/media"
				if info, err := os.Stat(mediaRun); err == nil && info.IsDir() {
					roots = append(roots, mediaRun)
				}
				continue
			}
			roots = append(roots, filepath.Join("/", name))
		}
	}
	if len(roots) == 0 {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			roots = append(roots, home)
		}
	}

	seen := make(map[string]bool)
	var items []youtube.MusicItem
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				if d != nil && d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				name := d.Name()
				if path != root && (strings.HasPrefix(name, ".") || skipSubDirs[name]) {
					return filepath.SkipDir
				}
				return nil
			}
			if !isLocalAudioFile(path) {
				return nil
			}
			info, err := d.Info()
			if err != nil || info.Size() < 10*1024 {
				return nil
			}
			abs, err := filepath.Abs(path)
			if err != nil {
				abs = path
			}
			if seen[abs] {
				return nil
			}
			seen[abs] = true
			items = append(items, localMusicItem(abs))
			return nil
		})
	}

	slices.SortFunc(items, func(a, b youtube.MusicItem) int {
		return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})
	return items
}

func (a *app) startLocalScan() {
	a.run(func() {
		items := scanLocalDriveMusic()
		a.update(func() {
			a.downloads.localSongs = items
			a.downloads.version++
			a.refresh()
		})
	})
}

func resolveLocalAudioArg(raw, cwd string) (string, bool) {
	if raw == "" || strings.HasPrefix(raw, "-") {
		return "", false
	}
	if strings.HasPrefix(raw, "raagnix://") {
		return "", false
	}
	path := raw
	if strings.HasPrefix(raw, "file://") {
		if u, err := url.Parse(raw); err == nil {
			path = u.Path
		}
	}
	if !filepath.IsAbs(path) {
		base := cwd
		if base == "" {
			base, _ = os.Getwd()
		}
		if base != "" {
			path = filepath.Join(base, path)
		}
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", false
	}
	info, err := os.Stat(abs)
	if err != nil || info.IsDir() || !isOpenableAudioFile(abs) {
		return "", false
	}
	return abs, true
}

func (a *app) openLocalArgs(args []string, cwd string) bool {
	var items []youtube.MusicItem
	for _, raw := range args {
		if abs, ok := resolveLocalAudioArg(raw, cwd); ok {
			items = append(items, localMusicItem(abs))
		}
	}
	if len(items) == 0 {
		return false
	}
	a.play(items[0], items)
	return true
}
