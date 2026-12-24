package main

import (
	"context"
	"crypto/sha256"
	"debug/pe"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed VERSION
var versionFile string
var version = strings.TrimSpace(versionFile)

const releaseAPI = "https://api.github.com/repositories/1501102759/releases/latest"
const releaseBase = "https://github.com/EmptyV0id-boop/Pulse/releases/download/"

var stable = regexp.MustCompile(`^v(0|[1-9][0-9]{0,7})\.(0|[1-9][0-9]{0,7})\.(0|[1-9][0-9]{0,7})$`)
var digestPattern = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)

type asset struct {
	Name, Digest string
	Size         int64
	URL          string `json:"browser_download_url"`
}
type release struct {
	Tag               string `json:"tag_name"`
	Body              string
	Draft, Prerelease bool
	Assets            []asset
}

func newer(tag, installed string) bool {
	a, b := stable.FindStringSubmatch(tag), stable.FindStringSubmatch("v"+installed)
	if a == nil || b == nil {
		return false
	}
	for j := 1; j <= 3; j++ {
		x, _ := strconv.Atoi(a[j])
		y, _ := strconv.Atoi(b[j])
		if x != y {
			return x > y
		}
	}
	return false
}
func (r release) binary() (asset, error) {
	if !r.Draft && !r.Prerelease && stable.MatchString(r.Tag) {
		for _, a := range r.Assets {
			if a.Name == "Pulse.exe" && a.URL == releaseBase+r.Tag+"/Pulse.exe" && a.Size > 0 && a.Size <= 64<<20 && digestPattern.MatchString(a.Digest) {
				return a, nil
			}
		}
	}
	return asset{}, errors.New("No verified Windows asset for this release")
}

var client = &http.Client{Timeout: 90 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
	host := r.URL.Hostname()
	if len(via) > 4 || r.URL.Scheme != "https" || !(host == "github.com" || host == "api.github.com" || host == "release-assets.githubusercontent.com" || host == "objects.githubusercontent.com") {
		return errors.New("unexpected release redirect")
	}
	return nil
}}

func get(url string) (io.ReadCloser, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Pulse-Windows/"+version)
	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.New("Could not reach GitHub. Try again later.")
	}
	if resp.StatusCode != 200 {
		resp.Body.Close()
		return nil, fmt.Errorf("GitHub returned %d. Try again later.", resp.StatusCode)
	}
	return resp.Body, nil
}
func check() (release, error) {
	var r release
	body, e := get(releaseAPI)
	if e != nil {
		return r, e
	}
	defer body.Close()
	if json.NewDecoder(io.LimitReader(body, 2<<20)).Decode(&r) != nil || !stable.MatchString(r.Tag) || r.Draft || r.Prerelease {
		return release{}, errors.New("Invalid release metadata")
	}
	if newer(r.Tag, version) {
		_, e = r.binary()
	}
	return r, e
}

var percent atomic.Int64

func verify(dst io.Writer, src io.Reader, a asset) error {
	hash := sha256.New()
	out := io.MultiWriter(dst, hash)
	buf := make([]byte, 64<<10)
	var total int64
	for {
		n, e := src.Read(buf)
		total += int64(n)
		if total > a.Size || a.Size <= 0 {
			return errors.New("Unexpected update size")
		}
		if n > 0 {
			if _, err := out.Write(buf[:n]); err != nil {
				return err
			}
			percent.Store(total * 100 / a.Size)
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return errors.New("Download interrupted")
		}
	}
	if total != a.Size || fmt.Sprintf("sha256:%x", hash.Sum(nil)) != a.Digest {
		return errors.New("Update checksum mismatch")
	}
	return nil
}
func stage(r release, dir string) (string, error) {
	a, e := r.binary()
	if e != nil {
		return "", e
	}
	body, e := get(a.URL)
	if e != nil {
		return "", e
	}
	defer body.Close()
	f, e := os.CreateTemp(dir, "Pulse-download-*.exe")
	if e != nil {
		return "", e
	}
	tmp := f.Name()
	success := false
	defer func() {
		if !success {
			os.Remove(tmp)
		}
	}()
	e = verify(f, body, a)
	closeErr := f.Close()
	if e != nil {
		return "", e
	}
	if closeErr != nil {
		return "", closeErr
	}
	file, e := pe.Open(tmp)
	if e != nil {
		return "", errors.New("Invalid Windows executable")
	}
	file.Close()
	if file.Machine != pe.IMAGE_FILE_MACHINE_AMD64 {
		return "", errors.New("Wrong CPU architecture")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	b, e := exec.CommandContext(ctx, tmp, "--pulse-version").Output()
	if e != nil || "v"+strings.TrimSpace(string(b)) != r.Tag {
		return "", errors.New("New Pulse build failed its version check")
	}
	success = true
	return tmp, nil
}

// Keep the old executable until the new build has successfully started.
func swap(path, tmp string, start func(string) error) error {
	backup := path + ".previous"
	if err := os.Rename(path, backup); err != nil {
		return err
	}
	err := os.Rename(tmp, path)
	if err == nil {
		err = start(path)
		if err != nil {
			os.Remove(path)
		}
	}
	if err != nil {
		if restore := os.Rename(backup, path); restore != nil {
			return fmt.Errorf("Restore %s manually: %w", backup, restore)
		}
	}
	return err
}

var updateLock sync.Mutex

func updates(w http.ResponseWriter, req *http.Request, op string, quit chan struct{}) {
	w.Header().Set("Content-Type", "application/json")
	respond := func(m M) { m["version"] = version; json.NewEncoder(w).Encode(m) }
	fail := func(e error) { respond(M{"error": e.Error()}) }
	if op == "progress" {
		respond(M{"percent": percent.Load()})
		return
	}
	if !updateLock.TryLock() {
		fail(errors.New("Another check is running"))
		return
	}
	defer updateLock.Unlock()
	percent.Store(0)
	r, e := check()
	if e != nil {
		fail(e)
		return
	}
	if op == "check" {
		respond(M{"available": newer(r.Tag, version), "tag": r.Tag, "notes": r.Body})
		return
	}
	if !newer(r.Tag, version) || req.Header.Get("X-Pulse-Version") != r.Tag {
		fail(errors.New("Release changed. Check again."))
		return
	}
	path, e := os.Executable()
	if e != nil {
		fail(e)
		return
	}
	tmp, e := stage(r, filepath.Dir(path))
	if e != nil {
		fail(e)
		return
	}
	defer os.Remove(tmp)
	if req.Context().Err() != nil {
		return
	}
	e = swap(path, tmp, func(p string) error { return exec.Command(p, "--after-update").Start() })
	if e != nil {
		fail(e)
		return
	}
	respond(M{"installed": true})
	time.AfterFunc(time.Second, func() {
		select {
		case quit <- struct{}{}:
		default:
		}
	})
}

type prefs struct {
	Game, Target, Range, Color, Temp string
	FrameTime, Offline               bool
}

var refreshTargets = []int{60, 75, 90, 100, 120, 144, 165, 180, 200, 240, 280, 360, 480, 500, 540, 600}

func validTarget(s string) bool {
	for _, hz := range refreshTargets {
		if s == strconv.Itoa(hz) {
			return true
		}
	}
	return false
}
func (p prefs) valid() bool {
	game := p.Game == "Auto" || validProfile(p.Game)
	return game && regexp.MustCompile(`^#[0-9a-fA-F]{6}$`).MatchString(p.Color) && validTarget(p.Target) && regexp.MustCompile(`^(30|60|120)$`).MatchString(p.Range) && regexp.MustCompile(`^(85|75|65|55)$`).MatchString(p.Temp)
}
func settings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	root, e := os.UserConfigDir()
	if e != nil {
		http.Error(w, "Settings unavailable", 500)
		return
	}
	dir := filepath.Join(root, "Pulse")
	path := filepath.Join(dir, "settings.json")
	var p prefs
	if r.Method == "GET" {
		if b, e := os.ReadFile(path); e == nil && json.Unmarshal(b, &p) == nil && p.valid() {
			setPinned(p.Game)
			json.NewEncoder(w).Encode(p)
		} else {
			fmt.Fprint(w, "{}")
		}
		return
	}
	if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&p) != nil || !p.valid() {
		http.Error(w, "Invalid settings", 400)
		return
	}
	if os.MkdirAll(dir, 0700) != nil {
		http.Error(w, "Cannot create settings folder", 500)
		return
	}
	b, _ := json.Marshal(p)
	f, e := os.CreateTemp(dir, "prefs-*")
	if e == nil {
		defer os.Remove(f.Name())
		_, e = f.Write(b)
		closeErr := f.Close()
		if e == nil {
			e = closeErr
		}
		if e == nil {
			e = os.Rename(f.Name(), path)
		}
	}
	if e != nil {
		http.Error(w, "Could not save settings", 500)
		return
	}
	setPinned(p.Game)
	w.WriteHeader(204)
}
