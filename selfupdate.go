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
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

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
		return nil, errors.New(diagnosticText("Неверный адрес или публичный ключ канала обновлений"))
	}
	return ed25519.PublicKey(k), nil
}
func parseSignedRelease(raw []byte, key ed25519.PublicKey, now time.Time) (launcherRelease, error) {
	var r launcherRelease
	var s signedRelease
	if len(key) != ed25519.PublicKeySize || len(raw) > maxReleaseBytes {
		return r, errors.New(diagnosticText("Неверный ключ или размер манифеста"))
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
		return r, errors.New(diagnosticText("Подпись релиза не подтверждена"))
	}
	if e = json.Unmarshal(data, &r); e != nil {
		return r, e
	}
	expires, e := time.Parse(time.RFC3339, r.Expires)
	if e != nil || !expires.After(now) || expires.After(now.Add(180*24*time.Hour)) {
		return r, errors.New(diagnosticText("Манифест просрочен или имеет неверный срок действия"))
	}
	hash, e := hex.DecodeString(r.SHA256)
	if !launcherVersionPattern.MatchString(r.Version) || r.Platform != "windows-amd64" || !secureUpdateURL(r.URL) || e != nil || len(hash) != 32 || r.Size < 1 || r.Size > maxInstallerBytes || len(r.Notes) > 4000 {
		return r, errors.New(diagnosticText("Некорректные данные релиза"))
	}
	return r, nil
}
func updateHTTP() *http.Client {
	return &http.Client{Timeout: 150 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 || !secureUpdateURL(req.URL.String()) {
			return errors.New(diagnosticText("Небезопасное перенаправление"))
		}
		return nil
	}}
}
func updateGet(ctx context.Context, c *http.Client, raw string) (*http.Response, error) {
	if !secureUpdateURL(raw) {
		return nil, errors.New(diagnosticText("Требуется HTTPS"))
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
		return nil, updateStatusError(res.StatusCode)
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
	return downloadLauncherInstallerProgress(ctx,c,r,dir,20*time.Second,nil)
}

type installerProgressWriter struct {
	writer io.Writer
	size,written int64
	percent int
	onProgress func(int)
	onWrite func()
}
func (p *installerProgressWriter) Write(b []byte)(int,error){
	n,e:=p.writer.Write(b)
	if n>0{
		p.written+=int64(n)
		if p.onWrite!=nil{p.onWrite()}
		percent:=int(min(p.size,p.written)*100/p.size)
		if percent>p.percent{p.percent=percent;if p.onProgress!=nil{p.onProgress(percent)}}
	}
	return n,e
}
var errInstallerIdle=diagnosticError("Сервер обновлений перестал передавать данные")

func downloadLauncherInstallerProgress(ctx context.Context,c *http.Client,r launcherRelease,dir string,idle time.Duration,notify func(int))(string,error){
	if !newerLauncherVersion(r.Version, launcherVersion) || r.Size <= 0 || r.Size > maxInstallerBytes || r.Platform != "windows-amd64" {
		return "", errors.New(diagnosticText("Неподходящая версия лаунчера"))
	}
	want, e := hex.DecodeString(r.SHA256)
	if e != nil || len(want) != 32 {
		return "", errors.New(diagnosticText("Неверная контрольная сумма"))
	}
	ctx,cancel:=context.WithCancelCause(ctx)
	defer cancel(nil)
	timer:=time.AfterFunc(idle,func(){cancel(errInstallerIdle)})
	defer timer.Stop()
	res, e := updateGet(ctx, c, r.URL)
	if e != nil {
		if cause:=context.Cause(ctx);cause!=nil{return "",cause}
		return "",e
	}
	timer.Reset(idle)
	defer res.Body.Close()
	if res.ContentLength >= 0 && res.ContentLength != r.Size {
		return "", errors.New(diagnosticText("Размер файла не совпадает с релизом"))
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
	w:=&installerProgressWriter{writer:io.MultiWriter(f,h),size:r.Size,onProgress:notify,onWrite:func(){timer.Reset(idle)}}
	n,e:=io.Copy(w,io.LimitReader(res.Body,r.Size+1))
	timer.Stop()
	if cause:=context.Cause(ctx);cause!=nil{return "",cause}
	if e!=nil{return "",e}
	if n != r.Size || !bytes.Equal(h.Sum(nil), want) {
		return "", errors.New(diagnosticText("Размер или SHA-256 установщика не совпадает"))
	}
	if e = f.Sync(); e != nil {
		return "", e
	}
	if e = f.Close(); e != nil {
		return "", e
	}
 	if cause:=context.Cause(ctx);cause!=nil{return "",cause}
	ok = true
	return path, nil
}


// Default beta channel trusts the fixed GitHub repository over HTTPS and
// requires GitHub's uploaded-asset SHA-256. A configured Ed25519 channel
// remains separate and never falls back to this channel after a failure.
const githubReleaseAPI = "https://api.github.com/repos/shiomaa/imorph-launcher/releases?per_page=100"
const githubAssetRoot = "https://github.com/shiomaa/imorph-launcher/releases/download/"

type githubAsset struct {
	Name string `json:"name"`
	State string `json:"state"`
	URL string `json:"browser_download_url"`
	Digest string `json:"digest"`
	Size int64 `json:"size"`
}
type githubRelease struct {
	Tag string `json:"tag_name"`
	Draft bool `json:"draft"`
	Prerelease bool `json:"prerelease"`
	Assets []githubAsset `json:"assets"`
}

func selectGitHubRelease(releases []githubRelease, current string) (launcherRelease, error) {
	var best launcherRelease
	newerFound:=false
	for _, r := range releases {
		if r.Draft || !strings.HasPrefix(r.Tag,"v") { continue }
		version := strings.TrimPrefix(r.Tag,"v")
		if r.Prerelease {
			if !strings.HasSuffix(version,"-beta") { continue }
			version = strings.TrimSuffix(version,"-beta")
		}
		if !launcherVersionPattern.MatchString(version) || !newerLauncherVersion(version,current) { continue }
		newerFound=true
		if best.Version != "" && !newerLauncherVersion(version,best.Version) { continue }
		name := "iMorphLauncher_Setup_"+version+".exe"
		expectedURL := githubAssetRoot+r.Tag+"/"+name
		for _, a := range r.Assets {
			if a.Name != name || a.State != "uploaded" || a.URL != expectedURL || a.Size <= 0 || a.Size > maxInstallerBytes || !strings.HasPrefix(a.Digest,"sha256:") { continue }
			hash := strings.TrimPrefix(a.Digest,"sha256:")
			digest,e := hex.DecodeString(hash)
			if e != nil || len(digest)!=32 { continue }
			best=launcherRelease{Version:version,Platform:"windows-amd64",URL:a.URL,SHA256:hash,Size:a.Size,Notes:diagnosticText("Источник: shiomaa/imorph-launcher. Целостность проверяется по SHA-256 GitHub; независимая подпись релиза не используется.")}
			break
		}
	}
	if best.Version==""&&newerFound{return best,errors.New(diagnosticText("Новая версия опубликована, но установщик или SHA-256 не подтверждены GitHub"))}
	return best,nil
}

func fetchGitHubRelease(ctx context.Context,c *http.Client) (launcherRelease,error) {
	// API redirects are not accepted: metadata must come from the pinned endpoint.
	req,e := http.NewRequestWithContext(ctx,http.MethodGet,githubReleaseAPI,nil)
	if e!=nil { return launcherRelease{},e }
	req.Header.Set("Accept","application/vnd.github+json")
	req.Header.Set("User-Agent","iMorphLauncher/"+launcherVersion)
	req.Header.Set("X-GitHub-Api-Version","2022-11-28")
	res,e := c.Do(req)
	if e!=nil { return launcherRelease{},e }
	defer res.Body.Close()
	if res.StatusCode!=200 || res.Request==nil || res.Request.URL.String()!=githubReleaseAPI { return launcherRelease{},fmt.Errorf(diagnosticText("GitHub: HTTP %d или неожиданный адрес"),res.StatusCode) }
	const maxMetadata=4<<20
	raw,e:=io.ReadAll(io.LimitReader(res.Body,maxMetadata+1))
	if e!=nil { return launcherRelease{},e }
	if len(raw)>maxMetadata { return launcherRelease{},errors.New(diagnosticText("Слишком большой ответ GitHub")) }
	var releases []githubRelease
	if e=json.Unmarshal(raw,&releases);e!=nil { return launcherRelease{},e }
	return selectGitHubRelease(releases,launcherVersion)
}

func launcherUpdatePresentation(current,available string,done,failed,checking bool)(string,string){
	label:="Проверить обновления лаунчера"
	status:=fmt.Sprintf(localized("Установлена версия %s", "Installed version %s"), current)
	switch {
	case failed: return label,status+localized(" · проверка не удалась", " · check failed")
	case newerLauncherVersion(available,current): return fmt.Sprintf(localized("Обновить лаунчер до %s", "Update launcher to %s"), available),status+fmt.Sprintf(localized(" · доступна %s", " · %s available"), available)
	case checking: return label,status+localized(" · проверка…", " · checking…")
	case done: return label,status+localized(" · обновлений нет", " · up to date")
	default: return label,status
	}
}

type updateStatusError int
func(e updateStatusError)Error()string{return fmt.Sprintf(diagnosticText("Ошибка источника обновлений: HTTP %d"),int(e))}
func retryableUpdateError(e error)bool{
	if e==nil||errors.Is(e,context.Canceled){return false}
	if errors.Is(e,errInstallerIdle)||errors.Is(e,io.ErrUnexpectedEOF)||errors.Is(e,io.EOF)||errors.Is(e,context.DeadlineExceeded){return true}
	var status updateStatusError
	if errors.As(e,&status){return status==408||status==429||status>=500&&status<=599}
	var n net.Error
	return errors.As(e,&n)&&n.Timeout()
}
