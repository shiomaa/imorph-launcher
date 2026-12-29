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
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"path"
	"syscall"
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
var errMegaRedirect=errors.New("Небезопасный адрес перенаправления MEGA")
var megaSystemProxy=func()(string,string){return "",""}

// Respect explicit process proxy configuration first. Otherwise, use a
// configured Windows manual proxy for this downloader only (no PAC/WPAD).
func megaHTTP() *http.Client {
	t:=http.DefaultTransport.(*http.Transport).Clone()
	explicit:=false
	for _,key:=range []string{"HTTPS_PROXY","https_proxy","HTTP_PROXY","http_proxy","NO_PROXY","no_proxy"}{if os.Getenv(key)!=""{explicit=true;break}}
	if !explicit{
		proxy,bypass:=megaSystemProxy()
		if proxy!=""{t.Proxy=func(r *http.Request)(*url.URL,error){return manualMegaProxy(proxy,bypass,r.URL)}}
	}
	return &http.Client{Transport:t,Timeout:5*time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 3 || !megaURLAllowed(r.URL) {return errMegaRedirect}
		return nil
	}}
}
var errMegaProxy=errors.New("Неподдерживаемая настройка прокси Windows")
func manualMegaProxy(config,bypass string,target *url.URL)(*url.URL,error){
	host:=strings.ToLower(target.Hostname())
	for _,rule:=range strings.FieldsFunc(strings.ToLower(bypass),func(r rune)bool{return r==';'||r==','||r==' '||r=='\t'}){
		if rule=="<local>"&&!strings.Contains(host,"."){return nil,nil}
		if match,_:=path.Match(rule,host);match{return nil,nil}
		if match,_:=path.Match(rule,strings.ToLower(target.Host));match{return nil,nil}
	}
	selected,common:="",""
	for _,part:=range strings.FieldsFunc(config,func(r rune)bool{return r==';'||r==' '||r=='\t'}){
		k,v,ok:=strings.Cut(part,"=")
		if !ok{common=part;continue}
		if strings.EqualFold(k,target.Scheme){selected=v}
	}
	if selected==""{selected=common}
	if selected==""{return nil,nil}
	if !strings.Contains(selected,"://"){selected="http://"+selected}
	u,e:=url.Parse(selected)
	if e!=nil||u.Hostname()==""||u.User!=nil||u.Path!=""||u.RawQuery!=""||u.Fragment!=""{return nil,errMegaProxy}
	switch u.Scheme{case "http","https","socks5","socks5h":return u,nil}
	return nil,errMegaProxy
}

type megaTransferError struct{message string;retry bool}
func(e *megaTransferError)Error()string{return e.message}
func megaHTTPError(stage string,status int)error{
	label:=fmt.Sprintf("%s: HTTP %d",stage,status)
	switch status{case 407:label+=" · прокси требует авторизацию";case 429,509:label+=" · ограничение загрузки MEGA"}
	return &megaTransferError{label,status==408||status==500||status==502||status==503||status==504}
}
func megaAPIError(code int)error{
	label:=fmt.Sprintf("MEGA: файл недоступен (код %d)",code)
	if code == -17 {label="MEGA: превышен лимит загрузки (код -17)"}
	return &megaTransferError{label,code == -3||code == -4||code == -18}
}
// Do not expose the original URL (temporary download tokens) or proxy secrets.
func megaNetworkError(stage string,req *http.Request,c *http.Client,e error)error{
	reason,retry:="сетевая ошибка",true
	var dns *net.DNSError;var ne net.Error;var errno syscall.Errno
	detail:=strings.ToLower(e.Error())
	switch{
	case errors.Is(e,context.Canceled):reason,retry="отменено",false
	case errors.Is(e,errMegaRedirect):reason,retry="неразрешённое перенаправление MEGA",false
	case errors.Is(e,errMegaProxy):reason,retry="неподдерживаемая настройка прокси Windows",false
	case errors.Is(e,context.DeadlineExceeded):reason="истекло время ожидания"
	case errors.As(e,&dns):reason="ошибка DNS"
	case strings.Contains(detail,"407")||strings.Contains(detail,"proxy authentication"):reason,retry="прокси требует авторизацию",false
	case strings.Contains(detail,"x509:")||strings.Contains(detail,"certificate"):reason,retry="ошибка сертификата TLS",false
	case errors.As(e,&ne)&&ne.Timeout():reason="истекло время ожидания"
	case strings.Contains(detail,"tls:"):reason,retry="ошибка соединения TLS",false
	case strings.Contains(detail,"proxyconnect"):reason="не удалось подключиться к прокси"
	case errors.Is(e,io.EOF)||errors.Is(e,io.ErrUnexpectedEOF):reason="соединение прервано"
	case strings.Contains(detail,"refused"):reason="в соединении отказано"
	case strings.Contains(detail,"reset")||strings.Contains(detail,"forcibly closed"):reason="соединение сброшено"
	}
	if errors.As(e,&errno){reason+=fmt.Sprintf(" (системный код %d)",uint64(errno))}
	route:=""
	if req!=nil{
		stage+=" · "+req.URL.Hostname()
		if c!=nil{if t,ok:=c.Transport.(*http.Transport);ok{
			if t.Proxy==nil{route=" · без HTTP-прокси"}else if p,pe:=t.Proxy(req);pe==nil{if p!=nil{route=" · через прокси"}else{route=" · без HTTP-прокси"}}
		}}
	}
	return &megaTransferError{stage+": "+reason+route,retry}
}
func retryMega(ctx context.Context,delay time.Duration,attempt func()(string,error),onRetry func(int))(string,error){
	for i:=1;i<=3;i++{
		if e:=ctx.Err();e!=nil{return "",e}
		p,e:=attempt()
		if e==nil{return p,nil}
		var transient *megaTransferError
		if i==3||!errors.As(e,&transient)||!transient.retry{return "",e}
		if onRetry!=nil{onRetry(i+1)}
		timer:=time.NewTimer(delay*time.Duration(i))
		select{case <-ctx.Done():timer.Stop();return "",ctx.Err();case <-timer.C:}
	}
	return "",errors.New("Загрузка не завершена")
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
			return megaNetworkError("Чтение архива MEGA",nil,nil,e)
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
		return m, megaNetworkError("Запрос метаданных MEGA",req,c,e)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return m, megaHTTPError("Метаданные MEGA",res.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, (1<<20)+1))
	if e != nil {
		return m, megaNetworkError("Чтение метаданных MEGA",req,c,e)
	}
	if len(b)>1<<20{return m,errors.New("Ответ MEGA слишком большой")}
	var a []json.RawMessage
	if json.Unmarshal(b, &a) != nil || len(a) != 1 {
		return m, errors.New("Не удалось распознать ответ MEGA")
	}
	var code int
	if json.Unmarshal(a[0], &code) == nil {
		return m, megaAPIError(code)
	}
	if e:=json.Unmarshal(a[0],&m);e==nil&&m.E!=0{return m,megaAPIError(m.E)}
	if json.Unmarshal(a[0], &m) != nil || m.G == "" || m.S <= 0 || m.S > maxMegaSize {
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
		return "", megaNetworkError("Скачивание архива MEGA",req,c,e)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", megaHTTPError("Скачивание архива MEGA",res.StatusCode)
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
