package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

const current = "mac-v1.4.2-beta.1"
const assetName = "Pulse-Mac-arm64.zip"
const baseURL = "https://github.com/EmptyV0id-boop/Pulse/releases/download/"
const api = "https://api.github.com/repos/EmptyV0id-boop/Pulse/releases?per_page=100"

type asset struct {
	Name, Digest string
	Size         int64
	URL          string `json:"browser_download_url"`
}
type releaseInfo struct {
	Tag    string `json:"tag_name"`
	Draft  bool
	Assets []asset
}
type offer struct {
	Tag  string
	File asset
}

var tagPattern = regexp.MustCompile(`^mac-v([0-9]{1,5})\.([0-9]{1,5})\.([0-9]{1,5})-beta\.([0-9]{1,5})$`)
var digestPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

func newer(a, b string) bool {
	x, y := tagPattern.FindStringSubmatch(a), tagPattern.FindStringSubmatch(b)
	if x == nil || y == nil {
		return false
	}
	for i := 1; i < len(x); i++ {
		v, _ := strconv.Atoi(x[i])
		u, _ := strconv.Atoi(y[i])
		if v != u {
			return v > u
		}
	}
	return false
}
func chooseUpdate(rows []releaseInfo, version string) (offer, error) {
	best := offer{Tag: version}
	seen := false
	for _, r := range rows {
		if r.Draft || !tagPattern.MatchString(r.Tag) {
			continue
		}
		seen = true
		if !newer(r.Tag, best.Tag) {
			continue
		}
		best = offer{Tag: r.Tag}
		for _, a := range r.Assets {
			if a.Name == assetName && a.URL == baseURL+r.Tag+"/"+assetName && a.Size > 0 && a.Size <= 64<<20 && digestPattern.MatchString(a.Digest) {
				best.File = a
			}
		}
	}
	if !seen || best.Tag != version && best.File.Size == 0 {
		return offer{}, errors.New("no verified Mac release")
	}
	return best, nil
}
func get(url string, limit int64) ([]byte, error) {
	client := http.Client{Timeout: 60 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		host := req.URL.Host
		if len(via) > 4 || req.URL.Scheme != "https" || (host != "github.com" && host != "release-assets.githubusercontent.com" && host != "objects.githubusercontent.com") {
			return errors.New("unexpected redirect")
		}
		return nil
	}}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, errors.New(resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if int64(len(b)) > limit {
		return nil, errors.New("release too large")
	}
	return b, err
}
func lookup(version string) (offer, error) {
	data, err := get(api, 8<<20)
	if err != nil {
		return offer{}, err
	}
	var rows []releaseInfo
	if err = json.Unmarshal(data, &rows); err != nil {
		return offer{}, err
	}
	return chooseUpdate(rows, version)
}

// Only unpack the exact application layout Pulse ships. Ignore directory entries.
func unpack(data []byte, a asset, root string) error {
	if int64(len(data)) != a.Size || fmt.Sprintf("sha256:%x", sha256.Sum256(data)) != a.Digest {
		return errors.New("release checksum mismatch")
	}
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil {
		return e
	}
	paths := map[string]os.FileMode{"MacOS/Pulse": 0755, "Info.plist": 0644, "Resources/Pulse.icns": 0644, "Resources/purego-LICENSE.txt": 0644, "_CodeSignature/CodeResources": 0644}
	const prefix = "Pulse.app/Contents/"
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if len(f.Name) <= len(prefix) || f.Name[:len(prefix)] != prefix {
			return errors.New("unexpected file")
		}
		key := f.Name[len(prefix):]
		mode, ok := paths[key]
		if !ok || !f.Mode().IsRegular() || f.UncompressedSize64 > 64<<20 {
			return errors.New("invalid app layout")
		}
		delete(paths, key)
		dest := filepath.Join(root, f.Name)
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		src, err := f.Open()
		if err != nil {
			return err
		}
		dst, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			src.Close()
			return err
		}
		n, err := io.Copy(dst, io.LimitReader(src, 64<<20+1))
		src.Close()
		ce := dst.Close()
		if err != nil || ce != nil || uint64(n) != f.UncompressedSize64 {
			return errors.New("incomplete app")
		}
	}
	if len(paths) != 0 {
		return errors.New("missing app files")
	}
	return nil
}
