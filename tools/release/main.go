// Release publisher utility. Run on the maintainer's computer, never on an update client.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"time"
)

func die(e error) {
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
func validURL(s string) bool {
	u, e := url.Parse(s)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Fragment == ""
}
func writeNew(path string, b []byte, mode os.FileMode) error {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	ce := f.Close()
	if e != nil {
		return e
	}
	return ce
}
func encode(b []byte) string { return base64.StdEncoding.EncodeToString(b) }
func main() {
	a := os.Args[1:]
	if len(a) == 4 && a[0] == "keygen" {
		if !validURL(a[3]) {
			die(fmt.Errorf("manifest URL must be HTTPS"))
		}
		pub, priv, e := ed25519.GenerateKey(rand.Reader)
		die(e)
		die(writeNew(a[1], []byte(encode(priv)), 0600))
		b, e := json.MarshalIndent(map[string]string{"manifest_url": a[3], "public_key": encode(pub)}, "", "  ")
		die(e)
		die(writeNew(a[2], b, 0644))
		fmt.Println("Created private key and public configuration. NEVER publish the private key.")
		return
	}
	if len(a) == 7 && a[0] == "sign" {
		if !regexp.MustCompile(`^(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})(?:\.(0|[1-9][0-9]{0,5}))?$`).MatchString(a[3]) || !validURL(a[4]) {
			die(fmt.Errorf("invalid version or HTTPS URL"))
		}
		raw, e := os.ReadFile(a[1])
		die(e)
		key, e := base64.StdEncoding.DecodeString(string(raw))
		die(e)
		if len(key) != ed25519.PrivateKeySize {
			die(fmt.Errorf("invalid private key"))
		}
		f, e := os.Open(a[2])
		die(e)
		defer f.Close()
		h := sha256.New()
		n, e := io.Copy(h, io.LimitReader(f, (32<<20)+1))
		die(e)
		if n < 1 || n > 32<<20 {
			die(fmt.Errorf("invalid installer size"))
		}
		notes, e := os.ReadFile(a[5])
		die(e)
		if len(notes) > 4000 {
			die(fmt.Errorf("release notes too long"))
		}
		r, e := json.Marshal(map[string]any{"version": a[3], "platform": "windows-amd64", "url": a[4], "sha256": fmt.Sprintf("%x", h.Sum(nil)), "size": n, "expires": time.Now().UTC().Add(90 * 24 * time.Hour).Format(time.RFC3339), "notes": string(notes)})
		die(e)
		envelope, e := json.MarshalIndent(map[string]string{"payload": encode(r), "signature": encode(ed25519.Sign(ed25519.PrivateKey(key), r))}, "", "  ")
		die(e)
		die(writeNew(a[6], envelope, 0644))
		fmt.Println("Created signed manifest. Publish the installer and manifest, never the key.")
		return
	}
	fmt.Fprintln(os.Stderr, "Usage:\n  release keygen PRIVATE_KEY PUBLIC_CONFIG MANIFEST_HTTPS_URL\n  release sign PRIVATE_KEY SETUP_EXE VERSION INSTALLER_HTTPS_URL NOTES_TXT OUTPUT_MANIFEST")
	os.Exit(2)
}
