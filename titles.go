package main

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var steamField = regexp.MustCompile(`(?im)^\s*"(name|installdir)"[ \t]+"([^"\r\n]+)"`)
var buildSuffix = regexp.MustCompile(`(?i)(?:[-_ ](?:win32|win64|windows|x64|x86|shipping|release|development|dx11|dx12))+$`)

func cleanTitle(s string) string {
	if len(s) > 512 || !utf8.ValidString(s) || strings.ContainsAny(s, "\\/") {
		return ""
	}
	s = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.In(r, unicode.Cf) || unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)), " ")
	if strings.HasSuffix(strings.ToLower(s), ".exe") {
		return ""
	}
	switch strings.ToLower(s) {
	case "unity player", "unity", "unreal engine", "unreal engine 4", "unreal engine 5", "ue4game", "ue5game", "game", "windows game", "default company", "bootstrap packaged game", "microsoft windows operating system":
		return ""
	}
	return s
}

// Match the containing Steam install folder, even for nested engine binaries.
func steamTitle(path string) string {
	for dir := filepath.Dir(path); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		common := filepath.Dir(dir)
		root := filepath.Dir(common)
		if !strings.EqualFold(filepath.Base(common), "common") || !strings.EqualFold(filepath.Base(root), "steamapps") {
			continue
		}
		entries, err := os.ReadDir(root)
		if err != nil {
			return ""
		}
		for _, entry := range entries {
			if !entry.Type().IsRegular() || !strings.HasPrefix(entry.Name(), "appmanifest_") || !strings.HasSuffix(entry.Name(), ".acf") {
				continue
			}
			f, err := os.Open(filepath.Join(root, entry.Name()))
			if err != nil {
				continue
			}
			data, err := io.ReadAll(io.LimitReader(f, 16384))
			f.Close()
			if err != nil {
				continue
			}
			var name, install string
			for _, field := range steamField.FindAllSubmatch(data, 8) {
				switch strings.ToLower(string(field[1])) {
				case "name":
					name = string(field[2])
				case "installdir":
					install = string(field[2])
				}
				if name != "" && install != "" {
					break
				}
			}
			if strings.EqualFold(install, filepath.Base(dir)) {
				return cleanTitle(name)
			}
		}
		return ""
	}
	return ""
}

func fallbackTitle(key string) string {
	if !strings.HasSuffix(strings.ToLower(key), ".exe") {
		return key
	}
	base := key[:len(key)-4]
	name := buildSuffix.ReplaceAllString(base, "")
	name = strings.Join(strings.Fields(strings.ReplaceAll(name, "_", " ")), " ")
	if strings.EqualFold(name, "baldi") {
		return "Baldi"
	}
	if name == "" {
		return "Game"
	}
	return name
}
