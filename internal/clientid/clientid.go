// Package clientid provides a random ID that identifies this install of the
// client across restarts and self-updates.
//
// Anyone who knows the ID can upload as this client, so it must never be
// logged.
package clientid

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/ao-data/albiondata-client/log"
)

const (
	fileName = "albiondata-client-id"

	// Another client starting at the same moment may have created the file
	// but not written to it yet, so give it a little time to finish.
	readAttempts = 10
	readInterval = 20 * time.Millisecond
)

var (
	validID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

	// errMissing means there is no ID at a location, and one may be written.
	errMissing = errors.New("no client ID")
	errNoPath  = errors.New("location unavailable")
)

// Get returns this install's ID, creating it on first use. It returns "" if
// there is no ID and a new one can't be saved: an unsaved ID would look like
// a new client on every restart.
var Get = sync.OnceValue(func() string {
	var s store
	if exe, err := os.Executable(); err == nil {
		s.binaryPath = filepath.Join(filepath.Dir(exe), fileName)
	}
	if dir, err := os.UserConfigDir(); err == nil {
		s.userPath = filepath.Join(dir, "albiondata-client", fileName)
	}
	// Elsewhere, running under sudo could leave root-owned files in the
	// user's config directory.
	s.mirror = runtime.GOOS == "windows"

	id, err := s.load()
	if err != nil {
		log.Warnf("Could not save a client ID, uploads will continue without one: %v", err)
		return ""
	}
	return id
})

// store holds the two places an ID can be saved. An empty path means that
// location is unavailable.
type store struct {
	binaryPath string // next to the executable; takes priority
	userPath   string // in the user's config directory

	// mirror keeps both files in step. On Windows, the client can write next
	// to the executable in Program Files only when run as admin.
	mirror bool
}

func (s store) load() (string, error) {
	binaryID, binaryErr := readID(s.binaryPath)
	userID, userErr := readID(s.userPath)

	if binaryErr == nil {
		if s.mirror && userID != binaryID {
			switch {
			case userErr == nil:
				logCopyError(s.userPath, replaceID(s.userPath, binaryID))
			case errors.Is(userErr, errMissing):
				_, err := createID(s.userPath, binaryID)
				logCopyError(s.userPath, err)
			}
		}
		return binaryID, nil
	}

	if userErr == nil {
		if s.mirror && errors.Is(binaryErr, errMissing) {
			id, err := createID(s.binaryPath, userID)
			if err == nil {
				return id, nil
			}
			logCopyError(s.binaryPath, err)
		}
		return userID, nil
	}

	id := newID()
	var errs []error
	saved := false
	for _, path := range []string{s.binaryPath, s.userPath} {
		savedID, err := createID(path, id)
		if err != nil {
			logCopyError(path, err)
			errs = append(errs, err)
			continue
		}
		id, saved = savedID, true
		if !s.mirror {
			break
		}
	}
	if !saved {
		return "", errors.Join(errs...)
	}
	return id, nil
}

// newID returns a random UUIDv4. It doesn't use gouuid like the rest of the
// client because that library sets the wrong variant bits, which strict UUID
// parsers reject.
func newID() string {
	var b [16]byte
	rand.Read(b[:]) // never returns an error
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func logCopyError(path string, err error) {
	if err != nil {
		log.Debugf("Could not write the client ID file %q: %v", path, err)
	}
}

// readID returns the ID saved at path. The error is errMissing if there is no
// file or its contents aren't an ID; any other error means the file must be
// left alone.
func readID(path string) (string, error) {
	if path == "" {
		return "", errNoPath
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", errMissing
	}
	if err != nil {
		return "", err
	}
	id := strings.ToLower(strings.TrimSpace(string(data)))
	if !validID.MatchString(id) {
		return "", errMissing
	}
	return id, nil
}

// createID saves id at path and returns the ID now stored there. That is a
// different ID if another client saved one first.
func createID(path, id string) (string, error) {
	if path == "" {
		return "", errNoPath
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err == nil {
		_, err = f.WriteString(id)
		return id, errors.Join(err, f.Close())
	}
	if !errors.Is(err, fs.ErrExist) {
		return "", err
	}

	for range readAttempts {
		existing, err := readID(path)
		if err == nil {
			return existing, nil
		}
		if !errors.Is(err, errMissing) {
			return "", err
		}
		time.Sleep(readInterval)
	}
	return id, replaceID(path, id)
}

// replaceID overwrites the file at path in one step, so that other clients
// never read a partial ID.
func replaceID(path, id string) error {
	f, err := os.CreateTemp(filepath.Dir(path), fileName+"-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())

	_, writeErr := f.WriteString(id)
	// CreateTemp makes the file private, but a client run without sudo must
	// be able to read an ID saved by one run with it.
	chmodErr := os.Chmod(f.Name(), 0o644)
	if err := errors.Join(writeErr, chmodErr, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
