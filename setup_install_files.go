package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const maxLauncherBytes = 16 << 20

const (
	launcherStageMarker = "imorph-setup-stage-v1"
	launcherStageFile   = "payload.tmp"
)

type launcherReplacement struct {
	target, backup string
	installed      os.FileInfo
	newHash        [sha256.Size]byte
	previousHash   [sha256.Size]byte
	rename         func(string, string) error
}

func readLauncherFile(path string) ([]byte, os.FileInfo, error) {
	listed, err := os.Lstat(path)
	if err != nil {
		return nil, nil, err
	}
	if !listed.Mode().IsRegular() || listed.Size() > maxLauncherBytes {
		return nil, nil, fmt.Errorf(setupText("Недопустимый файл лаунчера: %s"), path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, nil, err
	}
	b, err := io.ReadAll(io.LimitReader(f, maxLauncherBytes+1))
	if err != nil {
		return nil, nil, err
	}
	if len(b) > maxLauncherBytes {
		return nil, nil, fmt.Errorf(setupText("Файл лаунчера слишком большой: %s"), path)
	}
	return b, info, nil
}

func launcherStageDir(destination string) string {
	return filepath.Join(filepath.Dir(destination), ".imorph-"+filepath.Base(destination)+".stage")
}

// Use a reserved directory beside each destination so the final rename stays
// on the same volume. The marker lets a subsequent setup reclaim even a partial
// write without scanning unrelated files. Callers hold the installation lease.
func prepareLauncherStage(destination string, create bool) (string, error) {
	dir := launcherStageDir(destination)
	if create {
		if err := ensureOrdinaryDirectory(dir); err != nil {
			return "", err
		}
	} else if err := ordinaryDirectory(dir, false); err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}

	marker := filepath.Join(dir, launcherStageMarker)
	info, err := os.Lstat(marker)
	if os.IsNotExist(err) {
		// A process may have stopped between creating the directory and
		// creating its marker. Claim only an empty directory.
		folder, err := os.Open(dir)
		if err != nil {
			return "", err
		}
		_, readErr := folder.Readdirnames(1)
		closeErr := folder.Close()
		if readErr == nil {
			return "", fmt.Errorf(setupText("Не удалось подтвердить служебную папку установщика: %s"), dir)
		}
		if readErr != io.EOF {
			return "", readErr
		}
		if closeErr != nil {
			return "", closeErr
		}
		if !create {
			return "", nil
		}
		file, err := os.OpenFile(marker, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return "", err
		}
		if err := file.Close(); err != nil {
			return "", err
		}
	} else if err != nil {
		return "", err
	} else if !info.Mode().IsRegular() || info.Size() != 0 {
		return "", fmt.Errorf(setupText("Не удалось подтвердить служебную папку установщика: %s"), dir)
	}

	path := filepath.Join(dir, launcherStageFile)
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() || info.Size() > maxLauncherBytes {
			return "", fmt.Errorf(setupText("Недопустимый файл лаунчера: %s"), path)
		}
		if err := os.Remove(path); err != nil {
			return "", err
		}
	} else if !os.IsNotExist(err) {
		return "", err
	}
	return path, nil
}

func stageLauncherFile(destination string, data []byte) (string, os.FileInfo, error) {
	path, err := prepareLauncherStage(destination, true)
	if err != nil {
		return "", nil, err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0700)
	if err != nil {
		return "", nil, err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err == nil {
		var actual []byte
		var info os.FileInfo
		actual, info, err = readLauncherFile(path)
		if err == nil {
			if bytes.Equal(actual, data) {
				return path, info, nil
			}
			err = fmt.Errorf(setupText("Не удалось проверить подготовленный файл: %s"), path)
		}
	}
	_ = os.Remove(path)
	return "", nil, err
}

// The caller holds the installation lease for replacement and verification.
// rename is injectable so tests can fail at the filesystem commit boundary.
func replaceLauncher(target, backup string, payload []byte, rename func(string, string) error) (*launcherReplacement, error) {
	for _, destination := range []string{target, backup} {
		if _, err := prepareLauncherStage(destination, false); err != nil {
			return nil, err
		}
	}
	old, _, err := readLauncherFile(target)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	hadPrevious := err == nil
	if hadPrevious && bytes.Equal(old, payload) {
		return nil, nil
	}

	staged, info, err := stageLauncherFile(target, payload)
	if err != nil {
		return nil, err
	}
	defer os.Remove(staged)
	replacement := &launcherReplacement{target: target, installed: info, newHash: sha256.Sum256(payload), rename: rename}
	if hadPrevious {
		if info, err := os.Lstat(backup); err == nil && !info.Mode().IsRegular() {
			return nil, fmt.Errorf(setupText("Недопустимый путь предыдущей версии: %s"), backup)
		} else if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		copyPath, _, err := stageLauncherFile(backup, old)
		if err != nil {
			return nil, err
		}
		defer os.Remove(copyPath)
		if err := rename(copyPath, backup); err != nil {
			return nil, err
		}
		replacement.backup = backup
		replacement.previousHash = sha256.Sum256(old)
	}

	if err := rename(staged, target); err != nil {
		return nil, fmt.Errorf(setupText("Не удалось заменить лаунчер. Закрой старое окно iMorph Launcher и повтори установку. %w"), err)
	}
	actual, installed, err := readLauncherFile(target)
	if err == nil && sha256.Sum256(actual) != replacement.newHash {
		err = errors.New(setupText("Проверка установленного лаунчера не пройдена"))
	}
	if err != nil {
		return nil, replacement.failed(err, false)
	}
	// Some filesystems give a file a new identity when moving it across
	// directories. The digest verifies the installed bytes. Use the verified
	// target's identity for any subsequent rollback.
	replacement.installed = installed
	return replacement, nil
}

// The caller must hold the lease. A relaunch failure occurs after releasing
// it, so rollback also verifies the installed bytes in that case.
func (r *launcherReplacement) failed(cause error, checkHash bool) error {
	if r == nil {
		return cause
	}
	if err := r.restore(checkHash); err != nil {
		if r.backup != "" {
			return fmt.Errorf(setupText("%w\nВосстановление не удалось: %v\nПуть резервной копии: %s"), cause, err, r.backup)
		}
		return fmt.Errorf(setupText("%w\nВосстановление не удалось: %v"), cause, err)
	}
	if r.backup != "" {
		return fmt.Errorf(setupText("%w\nПредыдущая версия восстановлена."), cause)
	}
	return cause
}

func (r *launcherReplacement) restore(checkHash bool) error {
	if err := ordinaryDirectory(filepath.Dir(r.target), false); err != nil {
		return err
	}
	current, info, err := readLauncherFile(r.target)
	if err != nil {
		return err
	}
	if !os.SameFile(r.installed, info) || (checkHash && sha256.Sum256(current) != r.newHash) {
		return fmt.Errorf(setupText("Файл лаунчера изменился: %s"), r.target)
	}
	if r.backup == "" {
		return os.Remove(r.target)
	}
	if err := ordinaryDirectory(filepath.Dir(r.backup), false); err != nil {
		return err
	}
	previous, _, err := readLauncherFile(r.backup)
	if err != nil {
		return err
	}
	if sha256.Sum256(previous) != r.previousHash {
		return fmt.Errorf(setupText("Резервная копия изменилась: %s"), r.backup)
	}
	path, _, err := stageLauncherFile(r.target, previous)
	if err != nil {
		return err
	}
	defer os.Remove(path)
	if err := r.rename(path, r.target); err != nil {
		return err
	}
	restored, _, err := readLauncherFile(r.target)
	if err != nil {
		return err
	}
	if sha256.Sum256(restored) != r.previousHash {
		return fmt.Errorf(setupText("Проверка восстановленного лаунчера не пройдена: %s"), r.target)
	}
	return nil
}
