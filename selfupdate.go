package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const launcherVersion = "0.12"
const maxInstallerBytes = 32 << 20
const maxReleaseBytes = 64 << 10

type updateConfig struct {
	ManifestURL string `json:"manifest_url"`
	PublicKey   string `json:"public_key"`
}
type signedRelease struct {
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
}
type launcherRelease struct {
	Version  string `json:"version"`
	Platform string `json:"platform"`
	URL      string `json:"url"`
	SHA256   string `json:"sha256"`
	Size     int64  `json:"size"`
	Expires  string `json:"expires"`
	Notes    string `json:"notes"`
}

var launcherVersionPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})(?:\.(0|[1-9][0-9]{0,5}))?$`)

func newerLauncherVersion(a, b string) bool {
	if !launcherVersionPattern.MatchString(a) || !launcherVersionPattern.MatchString(b) {
		return false
	}
	parse := func(s string) [3]int {
		var v [3]int
		for i, x := range strings.Split(s, ".") {
			v[i], _ = strconv.Atoi(x)
		}
		return v
	}
	x, y := parse(a), parse(b)
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}
func secureUpdateURL(raw string) bool {
	u, e := url.Parse(raw)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Fragment == "" && u.Opaque == ""
}
func validateUpdateConfig(c updateConfig) (ed25519.PublicKey, error) {
	k, e := base64.StdEncoding.DecodeString(c.PublicKey)
	if e != nil || len(k) != ed25519.PublicKeySize || !secureUpdateURL(c.ManifestURL) {
		return nil, errors.New("Неверный адрес или публичный ключ канала обновлений")
	}
	return ed25519.PublicKey(k), nil
}
func parseSignedRelease(raw []byte, key ed25519.PublicKey, now time.Time) (launcherRelease, error) {
	var r launcherRelease
	var s signedRelease
	if len(key) != ed25519.PublicKeySize || len(raw) > maxReleaseBytes {
		return r, errors.New("Неверный ключ или размер манифеста")
	}
	if e := json.Unmarshal(raw, &s); e != nil {
		return r, e
	}
	data, e := base64.StdEncoding.DecodeString(s.Payload)
	if e != nil {
		return r, e
	}
	sig, e := base64.StdEncoding.DecodeString(s.Signature)
	if e != nil || !ed25519.Verify(key, data, sig) {
		return r, errors.New("Подпись релиза не подтверждена")
	}
	if e = json.Unmarshal(data, &r); e != nil {
		return r, e
	}
	expires, e := time.Parse(time.RFC3339, r.Expires)
	if e != nil || !expires.After(now) || expires.After(now.Add(180*24*time.Hour)) {
		return r, errors.New("Манифест просрочен или имеет неверный срок действия")
	}
	hash, e := hex.DecodeString(r.SHA256)
	if !launcherVersionPattern.MatchString(r.Version) || r.Platform != "windows-amd64" || !secureUpdateURL(r.URL) || e != nil || len(hash) != 32 || r.Size < 1 || r.Size > maxInstallerBytes || len(r.Notes) > 4000 {
		return r, errors.New("Некорректные данные релиза")
	}
	return r, nil
}
func updateHTTP() *http.Client {
	return &http.Client{Timeout: 75 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 || !secureUpdateURL(req.URL.String()) {
			return errors.New("Небезопасное перенаправление")
		}
		return nil
	}}
}
func updateGet(ctx context.Context, c *http.Client, raw string) (*http.Response, error) {
	if !secureUpdateURL(raw) {
		return nil, errors.New("Требуется HTTPS")
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("User-Agent", "iMorphLauncher/"+launcherVersion)
	res, e := c.Do(req)
	if e != nil {
		return nil, e
	}
	if res.StatusCode != 200 || res.Request == nil || !secureUpdateURL(res.Request.URL.String()) {
		res.Body.Close()
		return nil, fmt.Errorf("Ошибка источника обновлений: HTTP %d", res.StatusCode)
	}
	return res, nil
}
func fetchLauncherRelease(ctx context.Context, c *http.Client, cfg updateConfig, now time.Time) (launcherRelease, error) {
	k, e := validateUpdateConfig(cfg)
	if e != nil {
		return launcherRelease{}, e
	}
	res, e := updateGet(ctx, c, cfg.ManifestURL)
	if e != nil {
		return launcherRelease{}, e
	}
	defer res.Body.Close()
	raw, e := io.ReadAll(io.LimitReader(res.Body, maxReleaseBytes+1))
	if e != nil {
		return launcherRelease{}, e
	}
	return parseSignedRelease(raw, k, now)
}
func downloadLauncherInstaller(ctx context.Context, c *http.Client, r launcherRelease, dir string) (string, error) {
	if !newerLauncherVersion(r.Version, launcherVersion) || r.Size <= 0 || r.Size > maxInstallerBytes || r.Platform != "windows-amd64" {
		return "", errors.New("Неподходящая версия лаунчера")
	}
	want, e := hex.DecodeString(r.SHA256)
	if e != nil || len(want) != 32 {
		return "", errors.New("Неверная контрольная сумма")
	}
	res, e := updateGet(ctx, c, r.URL)
	if e != nil {
		return "", e
	}
	defer res.Body.Close()
	if res.ContentLength >= 0 && res.ContentLength != r.Size {
		return "", errors.New("Размер файла не совпадает с релизом")
	}
	path := filepath.Join(dir, "launcher-setup.exe")
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
	if e != nil {
		return "", e
	}
	ok := false
	defer func() {
		f.Close()
		if !ok {
			os.Remove(path)
		}
	}()
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(f, h), io.LimitReader(res.Body, r.Size+1))
	if e != nil {
		return "", e
	}
	if n != r.Size || !bytes.Equal(h.Sum(nil), want) {
		return "", errors.New("Размер или SHA-256 установщика не совпадает")
	}
	if e = f.Sync(); e != nil {
		return "", e
	}
	if e = f.Close(); e != nil {
		return "", e
	}
	ok = true
	return path, nil
}
