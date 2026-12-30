package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Check each existing directory component, including the root. This is a
// preflight, not a guarantee against a concurrent filesystem substitution.
func ordinaryDirectory(path string, allowMissing bool) error {
	path = filepath.Clean(path)
	if !filepath.IsAbs(path) {
		return fmt.Errorf(diagnosticText("ожидался абсолютный путь: %s"), path)
	}
	parent := filepath.Dir(path)
	if parent != path {
		if e := ordinaryDirectory(parent, allowMissing); e != nil {
			return e
		}
	}
	st, e := os.Lstat(path)
	if allowMissing && os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	if !st.IsDir() || st.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return fmt.Errorf(diagnosticText("необычная папка: %s"), path)
	}
	return nil
}

func ensureOrdinaryDirectory(path string) error {
	if err := ordinaryDirectory(path, true); err != nil {
		return err
	}
	if err := os.MkdirAll(path, 0755); err != nil {
		return err
	}
	return ordinaryDirectory(path, false)
}

func readOrdinaryFile(path string, limit int64) ([]byte, bool, error) {
	if e := ordinaryDirectory(filepath.Dir(path), true); e != nil {
		return nil, false, e
	}
	st, e := os.Lstat(path)
	if os.IsNotExist(e) {
		return nil, false, nil
	}
	if e != nil {
		return nil, false, e
	}
	if !st.Mode().IsRegular() || st.Size() > limit {
		return nil, false, fmt.Errorf(diagnosticText("недопустимый файл или размер: %s"), path)
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, false, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, limit+1))
	if e != nil {
		return nil, false, e
	}
	if int64(len(b)) > limit {
		return nil, false, fmt.Errorf(diagnosticText("файл слишком большой: %s"), path)
	}
	return b, true, nil
}

func atomicDataFile(path string, b []byte) error {
	dir := filepath.Dir(path)
	if e := ensureOrdinaryDirectory(dir); e != nil {
		return e
	}
	if st, e := os.Lstat(path); e == nil && !st.Mode().IsRegular() {
		return fmt.Errorf(diagnosticText("необычный файл: %s"), path)
	} else if e != nil && !os.IsNotExist(e) {
		return e
	}
	f, e := os.CreateTemp(dir, ".imorph-state-*.tmp")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	return os.Rename(name, path)
}
