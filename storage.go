package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type folderSize struct {
	Path string
	Size int64
}
type storageReport struct {
	Drive             string
	Running, Canceled bool
	Count, Skipped    int
	Bytes             int64
	Categories        map[string]int64
	Folders           map[string][]folderSize
}

func newReport(root string) storageReport {
	return storageReport{Drive: root, Running: true, Categories: map[string]int64{}, Folders: map[string][]folderSize{}}
}
func (s *storageReport) addFolder(category, path string, size int64) {
	if size <= 0 {
		return
	}
	rows := s.Folders[category]
	if len(rows) == 12 && size <= rows[11].Size {
		return
	}
	rows = append(rows, folderSize{path, size})
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Size > rows[j].Size })
	if len(rows) > 12 {
		rows = rows[:12]
	}
	s.Folders[category] = rows
}
func folderKind(path string) string {
	p := "/" + strings.ToLower(strings.ReplaceAll(path, "\\", "/")) + "/"
	for _, marker := range []string{"/steamapps/", "/epic games/", "/xboxgames/", "/games/", "/.minecraft/", "/riot games/", "/gog galaxy/games/"} {
		if strings.Contains(p, marker) {
			return "Games"
		}
	}
	if strings.HasPrefix(p, "/windows/") || strings.HasPrefix(p, "/system volume information/") {
		return "Windows"
	}
	if strings.Contains(p, "/temp/") || strings.Contains(p, "/cache/") || strings.HasPrefix(p, "/$recycle.bin/") {
		return "Cache & temp"
	}
	if strings.HasPrefix(p, "/program files/") || strings.HasPrefix(p, "/program files (x86)/") || strings.HasPrefix(p, "/programdata/") {
		return "Apps"
	}
	return ""
}
func fileKind(folder, name string) string {
	if folder != "" {
		return folder
	}
	switch strings.ToLower(name) {
	case "pagefile.sys", "swapfile.sys", "hiberfil.sys":
		return "Windows"
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mkv", ".mp4", ".mov", ".avi", ".wmv", ".m4v", ".webm", ".flv", ".ts", ".m2ts":
		return "Video"
	case ".mp3", ".wav", ".m4a", ".opus", ".flac", ".ogg", ".aac", ".aiff":
		return "Audio"
	case ".jpg", ".png", ".jpeg", ".webp", ".avif", ".gif", ".tif", ".tiff", ".heic", ".psd", ".bmp", ".raw", ".dng":
		return "Images"
	case ".zip", ".rar", ".7z", ".iso", ".tar", ".gz", ".xz", ".bak", ".vhdx", ".vhd":
		return "Archives"
	case ".pdf", ".csv", ".txt", ".rtf", ".pptx", ".docx", ".doc", ".xlsx", ".xls", ".md", ".odt":
		return "Documents"
	case ".exe", ".dll", ".msi", ".msix", ".appx":
		return "Apps"
	}
	return "Other"
}

// Read directory metadata in batches. Keep only totals and the largest
// locations, never a filename inventory. Report progress on a bounded cadence.
func scanStorage(ctx context.Context, root string, skip func(os.FileInfo) bool, publish func(storageReport)) {
	s := newReport(root)
	next := time.Now()
	var walk func(string, int) int64
	walk = func(path string, depth int) int64 {
		if ctx.Err() != nil {
			return 0
		}
		info, err := os.Lstat(path)
		if depth > 128 || err != nil || !info.IsDir() || skip(info) {
			s.Skipped++
			return 0
		}
		dir, err := os.Open(path)
		if err != nil {
			s.Skipped++
			return 0
		}
		defer dir.Close()
		rel, _ := filepath.Rel(root, path)
		kind := folderKind(rel)
		local := map[string]int64{}
		var size, direct int64
		for ctx.Err() == nil {
			files, e := dir.Readdir(256)
			for _, f := range files {
				if ctx.Err() != nil {
					break
				}
				if skip(f) {
					s.Skipped++
					continue
				}
				if f.IsDir() {
					child := filepath.Join(path, f.Name())
					n := walk(child, depth+1)
					size += n
					if depth == 0 {
						s.addFolder("Root", child, n)
					}
					continue
				}
				if !f.Mode().IsRegular() || f.Size() < 0 {
					continue
				}
				n := f.Size()
				category := fileKind(kind, f.Name())
				local[category] += n
				s.Categories[category] += n
				s.Count++
				s.Bytes += n
				direct += n
			}
			if time.Now().After(next) {
				publish(s)
				next = time.Now().Add(600 * time.Millisecond)
			}
			if e != nil {
				if e != io.EOF {
					s.Skipped++
				}
				break
			}
		}
		for category, n := range local {
			s.addFolder(category, path, n)
		}
		s.addFolder("All", path, direct)
		if depth == 0 {
			s.addFolder("Root", root+" (loose files)", direct)
		}
		return size + direct
	}
	walk(root, 0)
	s.Running = false
	s.Canceled = ctx.Err() != nil
	publish(s)
}
