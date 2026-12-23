package main

// Public MEGA file downloads, using Go's standard TLS and AES implementations.
// Only file links with a complete public key are supported. No login or token.
import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const maxMegaSize int64 = 128 << 20

var megaID = regexp.MustCompile(`^[A-Za-z0-9_-]{8}$`)
var megaKey = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

func parseMegaLink(raw string) (string, []byte, error) {
	u, e := url.Parse(strings.TrimSpace(raw))
	if e != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || (u.Hostname() != "mega.nz" && u.Hostname() != "mega.co.nz" && u.Hostname() != "www.mega.nz") || u.RawQuery != "" {
		return "", nil, errors.New("Нужна публичная HTTPS-ссылка MEGA на файл")
	}
	var id, key string
	if strings.HasPrefix(u.Path, "/file/") {
		id = strings.TrimPrefix(u.Path, "/file/")
		key = u.Fragment
	} else if u.Path == "/" && strings.HasPrefix(u.Fragment, "!") {
		parts := strings.Split(strings.TrimPrefix(u.Fragment, "!"), "!")
		if len(parts) == 2 {
			id, key = parts[0], parts[1]
		}
	}
	if !megaID.MatchString(id) || !megaKey.MatchString(key) {
		return "", nil, errors.New("Ссылка MEGA неполная или ведёт не на файл")
	}
	b, e := base64.RawURLEncoding.Strict().DecodeString(key)
	if e != nil || len(b) != 32 {
		return "", nil, errors.New("Некорректный ключ MEGA")
	}
	return id, b, nil
}
func megaURLAllowed(u *url.URL) bool {
	if u == nil || u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return h == "mega.nz" || h == "mega.co.nz" || strings.HasSuffix(h, ".mega.nz") || strings.HasSuffix(h, ".mega.co.nz")
}
func megaHTTP() *http.Client {
	return &http.Client{Timeout: 5 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 3 || !megaURLAllowed(r.URL) {
			return errors.New("Небезопасный адрес перенаправления MEGA")
		}
		return nil
	}}
}
func megaCipher(key []byte) (cipher.Block, error) {
	if len(key) != 32 {
		return nil, errors.New("Неверный ключ MEGA")
	}
	k := make([]byte, 16)
	for i := range k {
		k[i] = key[i] ^ key[i+16]
	}
	return aes.NewCipher(k)
}
func megaName(at string, block cipher.Block) (string, error) {
	b, e := base64.RawURLEncoding.DecodeString(at)
	if e != nil || len(b) == 0 || len(b)%16 != 0 || len(b) > 65536 {
		return "", errors.New("Некорректные метаданные MEGA")
	}
	cipher.NewCBCDecrypter(block, make([]byte, 16)).CryptBlocks(b, b)
	b = bytes.TrimRight(b, "\x00")
	if !bytes.HasPrefix(b, []byte("MEGA")) {
		return "", errors.New("Не удалось расшифровать имя файла MEGA")
	}
	var a struct {
		N string `json:"n"`
	}
	if json.Unmarshal(b[4:], &a) != nil || !archivePattern.MatchString(a.N) {
		return "", errors.New("MEGA: ожидается оригинальный ZIP iMorph")
	}
	return a.N, nil
}

// Verify the file MAC defined by MEGA: CBC per chunk, then fold the chunk MACs.
func decryptMega(r io.Reader, w io.Writer, size int64, key []byte, progress func(int)) error {
	if size <= 0 || size > maxMegaSize {
		return errors.New("Недопустимый размер архива")
	}
	block, e := megaCipher(key)
	if e != nil {
		return e
	}
	iv := make([]byte, 16)
	copy(iv, key[16:24])
	ctr := cipher.NewCTR(block, iv)
	copy(iv[8:], iv[:8])
	var aggregate [16]byte
	var done int64
	buf := make([]byte, 1<<20)
	for chunk := int64(128 << 10); done < size; {
		n := chunk
		if n > size-done {
			n = size - done
		}
		b := buf[:int(n)]
		if _, e = io.ReadFull(r, b); e != nil {
			return errors.New("Загрузка MEGA прервана")
		}
		ctr.XORKeyStream(b, b)
		var mac [16]byte
		copy(mac[:], iv)
		for off := 0; off < len(b); off += 16 {
			var pad [16]byte
			copy(pad[:], b[off:])
			for j := 0; j < 16; j++ {
				mac[j] ^= pad[j]
			}
			block.Encrypt(mac[:], mac[:])
		}
		for j := 0; j < 16; j++ {
			aggregate[j] ^= mac[j]
		}
		block.Encrypt(aggregate[:], aggregate[:])
		if _, e = w.Write(b); e != nil {
			return e
		}
		done += n
		if progress != nil {
			progress(int(done * 100 / size))
		}
		if chunk < 1<<20 {
			chunk += 128 << 10
		}
	}
	var actual [8]byte
	for j := 0; j < 4; j++ {
		actual[j] = aggregate[j] ^ aggregate[j+4]
		actual[j+4] = aggregate[j+8] ^ aggregate[j+12]
	}
	if subtle.ConstantTimeCompare(actual[:], key[24:32]) != 1 {
		return errors.New("Проверка целостности MEGA не пройдена")
	}
	var extra [1]byte
	n, e := io.ReadFull(r, extra[:])
	if n != 0 || e != io.EOF {
		return errors.New("Размер загрузки MEGA не совпадает")
	}
	return nil
}

type megaMeta struct {
	G  string `json:"g"`
	S  int64  `json:"s"`
	At string `json:"at"`
	E  int    `json:"e"`
}

func getMegaMeta(ctx context.Context, c *http.Client, id string) (megaMeta, error) {
	var m megaMeta
	payload, _ := json.Marshal([]map[string]interface{}{{"a": "g", "g": 1, "p": id, "ssl": 2}})
	req, e := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("https://g.api.mega.co.nz/cs?id=%d", time.Now().UnixNano()&0x7fffffff), bytes.NewReader(payload))
	if e != nil {
		return m, e
	}
	req.Header.Set("Content-Type", "application/json")
	res, e := c.Do(req)
	if e != nil {
		return m, errors.New("Не удалось подключиться к MEGA")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return m, fmt.Errorf("MEGA: HTTP %d", res.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if e != nil {
		return m, e
	}
	var a []json.RawMessage
	if json.Unmarshal(b, &a) != nil || len(a) != 1 {
		return m, errors.New("Не удалось распознать ответ MEGA")
	}
	var code int
	if json.Unmarshal(a[0], &code) == nil {
		return m, fmt.Errorf("MEGA: файл недоступен (код %d)", code)
	}
	if json.Unmarshal(a[0], &m) != nil || m.E != 0 || m.G == "" || m.S <= 0 || m.S > maxMegaSize {
		return m, errors.New("MEGA: файл недоступен, лимит или неверные метаданные")
	}
	return m, nil
}

// dir must be a private temporary directory created by the caller. On failure, no usable file remains.
func downloadMega(ctx context.Context, c *http.Client, raw, dir, game, morph string, progress func(int)) (string, error) {
	return downloadMegaEdition(ctx, c, raw, dir, game, morph, "Base", progress)
}
func downloadMegaEdition(ctx context.Context, c *http.Client, raw, dir, game, morph, edition string, progress func(int)) (string, error) {
	id, key, e := parseMegaLink(raw)
	if e != nil {
		return "", e
	}
	m, e := getMegaMeta(ctx, c, id)
	if e != nil {
		return "", e
	}
	block, _ := megaCipher(key)
	name, e := megaName(m.At, block)
	if e != nil {
		return "", e
	}
	parts, ok := archiveDetails(name)
	if !ok || parts.Edition != edition || parts.Game != game || (morph != "" && parts.Morph != morph) {
		return "", errors.New("Архив по ссылке не соответствует выбранной игре, варианту или версии iMorph")
	}
	u, e := url.Parse(m.G)
	if e != nil || !megaURLAllowed(u) {
		return "", errors.New("MEGA вернула неподдерживаемый адрес загрузки")
	}
	req, e := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if e != nil {
		return "", e
	}
	res, e := c.Do(req)
	if e != nil {
		return "", errors.New("Не удалось скачать архив MEGA")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", fmt.Errorf("MEGA: загрузка HTTP %d (возможен лимит)", res.StatusCode)
	}
	if res.ContentLength >= 0 && res.ContentLength != m.S {
		return "", errors.New("Размер архива MEGA не совпадает")
	}
	tmp := filepath.Join(dir, "download.part")
	f, e := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return "", e
	}
	defer os.Remove(tmp)
	e = decryptMega(res.Body, f, m.S, key, progress)
	ce := f.Close()
	if e != nil {
		return "", e
	}
	if ce != nil {
		return "", ce
	}
	if e = ctx.Err(); e != nil {
		return "", e
	}
	dest := filepath.Join(dir, name)
	if e = os.Rename(tmp, dest); e != nil {
		return "", e
	}
	return dest, nil
}
