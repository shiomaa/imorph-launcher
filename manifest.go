package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Every regular file from the selected archive is recorded, not just the DLL and EXE.
// Extra files that the program creates later are not considered archive files.
var reservedName = regexp.MustCompile(`(?i)^(CON|PRN|AUX|NUL|COM[1-9]|LPT[1-9])$`)

func safeRel(n string) bool {
	if n == "" || strings.Contains(n, "\\") {
		return false
	}
	for _, p := range strings.Split(n, "/") {
		if p == "" || p == "." || p == ".." || strings.ContainsAny(p, `:<>"|?*`) || strings.HasSuffix(p, ".") || strings.HasSuffix(p, " ") || reservedName.MatchString(strings.Split(p, ".")[0]) {
			return false
		}
		for _, r := range p {
			if r < 32 {
				return false
			}
		}
	}
	return true
}
func sortedNames(m map[string]string) []string {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
func checkManifest(root string, m map[string]string) error {
	if len(m) == 0 {
		return fmt.Errorf("нет полной регистрации файлов")
	}
	hasDLL, hasEXE := false, false
	seen := map[string]bool{}
	for _, n := range sortedNames(m) {
		expected := m[n]
		b, e := hex.DecodeString(expected)
		if !safeRel(n) || e != nil || len(b) != sha256.Size || seen[strings.ToLower(n)] {
			return fmt.Errorf("некорректная запись: %s", n)
		}
		seen[strings.ToLower(n)] = true
		if strings.EqualFold(n, "iMorph.dll") {
			hasDLL = true
		}
		if strings.EqualFold(n, "RuniMorph.exe") {
			hasEXE = true
		}
		// Reject symlinks for the file and each directory in its relative path.
		target := root
		for _, part := range strings.Split(n, "/") {
			target = filepath.Join(target, part)
			st, e := os.Lstat(target)
			if e != nil {
				return fmt.Errorf("не найден или недоступен %s", n)
			}
			if st.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("ссылка вместо файла: %s", n)
			}
		}
		st, e := os.Stat(target)
		if e != nil || !st.Mode().IsRegular() {
			return fmt.Errorf("недопустимый файл %s", n)
		}
		f, e := os.Open(target)
		if e != nil {
			return fmt.Errorf("ошибка чтения %s", n)
		}
		h := sha256.New()
		_, e = io.Copy(h, f)
		f.Close()
		if e != nil {
			return fmt.Errorf("ошибка чтения %s", n)
		}
		if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), expected) {
			return fmt.Errorf("изменён %s", n)
		}
	}
	if !hasDLL || !hasEXE {
		return fmt.Errorf("в регистрации нет основных файлов")
	}
	return nil
}
func copyManifest(src, dst string, m map[string]string) error {
	if e := checkManifest(src, m); e != nil {
		return e
	}
	for _, n := range sortedNames(m) {
		target := filepath.Join(dst, filepath.FromSlash(n))
		if e := os.MkdirAll(filepath.Dir(target), 0755); e != nil {
			return e
		}
		r, e := os.Open(filepath.Join(src, filepath.FromSlash(n)))
		if e != nil {
			return e
		}
		w, e := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			r.Close()
			return e
		}
		_, e = io.Copy(w, r)
		ce := w.Close()
		r.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
	}
	return checkManifest(dst, m)
}
