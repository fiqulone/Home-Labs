package httpapi

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"golang.org/x/sys/unix"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func medium(path string) string {
	var st unix.Statfs_t
	if unix.Statfs(path, &st) != nil {
		return ""
	}
	switch uint32(st.Type) {
	case 0x6969:
		return "NFS"
	case 0xff534d42, 0xfe534d42:
		return "SMB"
	}
	return "Lokal"
}
func RegisterNAS(state, home, arg string) error {
	_, path, ok := strings.Cut(arg, "=")
	if !ok || (medium(path) != "NFS" && medium(path) != "SMB") {
		return errors.New("pasang NFS atau SMB di Linux sebelum pendaftaran NAS")
	}
	return RegisterVolume(state, home, arg)
}
func digestJob(path string, j *backupTask) string {
	if !j.live() || !regular(path) {
		return ""
	}
	f, e := os.Open(path)
	if e != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(backupWriter{h, j}, f); e != nil {
		return ""
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

const nasAuthStatus = "Perlu autentikasi ulang NAS"

var nasRetryDelays = []time.Duration{200 * time.Millisecond, time.Second}

func nasAuthFault(e error) bool {
	return errors.Is(e, unix.EACCES) || errors.Is(e, unix.EPERM) || errors.Is(e, unix.ESTALE) || errors.Is(e, unix.EKEYEXPIRED) || errors.Is(e, unix.EKEYREVOKED)
}
func nasRetryFault(e error) bool {
	return errors.Is(e, unix.EACCES) || errors.Is(e, unix.ESTALE) || errors.Is(e, unix.EKEYEXPIRED) || errors.Is(e, unix.EKEYREVOKED)
}

var nasAuthProbe = func(v volumeSpec) error {
	kind := v.Kind
	if kind == "" {
		kind = medium(v.Root)
	}
	if kind != "NFS" && kind != "SMB" {
		return nil
	}
	f, e := os.Open(v.Root + "/HomeLabsBackup/.volume")
	if e != nil {
		return e
	}
	defer f.Close()
	_, e = f.Read(make([]byte, 1))
	if errors.Is(e, io.EOF) {
		return nil
	}
	return e
}

func (m *module) nasVolumeAuthFault(volume string) bool {
	if volume == "" || volume == "home" || !safeName.MatchString(volume) {
		return false
	}
	var v volumeSpec
	return readJSON(m.dir+"/drive-"+volume, &v) && v.Name == volume && nasAuthFault(nasAuthProbe(v))
}
func nasRetryWait(j *backupTask, delay time.Duration) bool {
	deadline := time.Now().Add(delay)
	for time.Now().Before(deadline) {
		if !j.live() {
			return false
		}
		time.Sleep(min(10*time.Millisecond, time.Until(deadline)))
	}
	return j.live()
}
func retryNASAuth(j *backupTask, op func() (bool, error)) bool {
	for attempt := 0; ; attempt++ {
		ok, e := op()
		if ok || !nasRetryFault(e) || attempt >= len(nasRetryDelays) || !j.live() {
			return ok
		}
		if !nasRetryWait(j, nasRetryDelays[attempt]) {
			return false
		}
	}
}
func publishCopy(src, dst string) bool { return publishCopyJob(src, dst, nil) }
func publishCopyJob(src, dst string, j *backupTask) bool {
	return publishCopyExpected(src, dst, j, "")
}
func publishCopyExpected(src, dst string, j *backupTask, expected string) bool {
	return retryNASAuth(j, func() (bool, error) { return publishCopyOnce(src, dst, j, expected) })
}
func probeReadable(path string) error {
	st, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if !st.Mode().IsRegular() {
		return nil
	}
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	return f.Close()
}
func adoptCopy(dst, dir, hash string, j *backupTask) (bool, error) {
	if digestJob(dst, j) == hash {
		e := syncDir(dir)
		return e == nil, e
	}
	if !j.live() {
		return false, nil
	}
	return false, probeReadable(dst)
}
func publishCopyOnce(src, dst string, j *backupTask, expected string) (bool, error) {
	if !j.live() {
		return false, nil
	}
	hash := expected
	if hash == "" {
		if !regular(src) {
			return false, probeReadable(src)
		}
		hash = digestJob(src, j)
		if hash == "" {
			return false, probeReadable(src)
		}
	}
	dir := filepath.Dir(dst)
	if _, e := os.Lstat(dst); e == nil {
		return adoptCopy(dst, dir, hash, j)
	} else if !os.IsNotExist(e) {
		return false, e
	}
	if !regular(src) || !j.live() {
		return false, nil
	}
	source, e := os.Open(src)
	if e != nil {
		return false, e
	}
	defer source.Close()
	f, e := os.CreateTemp(dir, ".part-")
	if e != nil {
		return false, e
	}
	defer os.Remove(f.Name())
	_, e = io.Copy(countedWriter{f, j}, source)
	syncErr := f.Sync()
	closeErr := f.Close()
	if e != nil || syncErr != nil || closeErr != nil || !j.live() {
		return false, errors.Join(e, syncErr, closeErr)
	}
	if digestJob(f.Name(), j) != hash || !j.live() {
		return false, probeReadable(f.Name())
	}
	if e = unix.Renameat2(unix.AT_FDCWD, f.Name(), unix.AT_FDCWD, dst, unix.RENAME_NOREPLACE); e != nil {
		if errors.Is(e, unix.EEXIST) {
			return adoptCopy(dst, dir, hash, j)
		}
		if !errors.Is(e, unix.ENOSYS) && !errors.Is(e, unix.EINVAL) && !errors.Is(e, unix.EXDEV) && !errors.Is(e, unix.EPERM) {
			return false, e
		}
		if linkErr := os.Link(f.Name(), dst); linkErr != nil {
			ok, adoptErr := adoptCopy(dst, dir, hash, j)
			if !ok && adoptErr == nil && nasRetryFault(linkErr) {
				adoptErr = linkErr
			}
			return ok, adoptErr
		}
	}
	return adoptCopy(dst, dir, hash, j)
}
