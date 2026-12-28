package clientid

import (
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"testing"
)

const (
	idA = "11111111-1111-4111-8111-111111111111"
	idB = "22222222-2222-4222-8222-222222222222"
)

var uuidV4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func newStore(t *testing.T, mirror bool) store {
	t.Helper()
	return store{
		binaryPath: filepath.Join(t.TempDir(), fileName),
		userPath:   filepath.Join(t.TempDir(), "albiondata-client", fileName),
		mirror:     mirror,
	}
}

// unwritablePath returns a path that can't be created, because its parent
// is a regular file. Unlike permission bits, this also works on Windows and
// when the tests run as root.
func unwritablePath(t *testing.T) string {
	t.Helper()
	parent := filepath.Join(t.TempDir(), "file")
	write(t, parent, "")
	return filepath.Join(parent, fileName)
}

func write(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading ID file: %v", err)
	}
	if got := string(data); got != want {
		t.Fatalf("%s contains %q, want %q", path, got, want)
	}
}

func assertAbsent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected %s not to exist, stat error = %v", path, err)
	}
}

func mustLoad(t *testing.T, s store) string {
	t.Helper()
	id, err := s.load()
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if !uuidV4.MatchString(id) {
		t.Fatalf("load returned %q, want a lowercase UUIDv4", id)
	}
	return id
}

func assertLoads(t *testing.T, s store, want string) {
	t.Helper()
	if got := mustLoad(t, s); got != want {
		t.Fatalf("load returned %q, want %q", got, want)
	}
}

func TestLoad_CreatesAndReuses(t *testing.T) {
	s := newStore(t, false)
	id := mustLoad(t, s)
	assertLoads(t, s, id)
	assertFile(t, s.binaryPath, id)
	assertAbsent(t, s.userPath)
}

func TestLoad_FallsBackToUserDir(t *testing.T) {
	s := newStore(t, false)
	s.binaryPath = unwritablePath(t)
	id := mustLoad(t, s)
	assertFile(t, s.userPath, id)
	assertLoads(t, s, id)
}

func TestLoad_PrefersExistingUserID(t *testing.T) {
	s := newStore(t, false)
	write(t, s.userPath, idA)
	assertLoads(t, s, idA)
	assertAbsent(t, s.binaryPath)
}

func TestLoad_MirrorCreatesBoth(t *testing.T) {
	s := newStore(t, true)
	id := mustLoad(t, s)
	assertFile(t, s.binaryPath, id)
	assertFile(t, s.userPath, id)
}

func TestLoad_MirrorCopiesUserToBinary(t *testing.T) {
	s := newStore(t, true)
	write(t, s.userPath, idA)
	assertLoads(t, s, idA)
	assertFile(t, s.binaryPath, idA)
}

func TestLoad_MirrorCopiesBinaryToUser(t *testing.T) {
	s := newStore(t, true)
	write(t, s.binaryPath, idA)
	assertLoads(t, s, idA)
	assertFile(t, s.userPath, idA)
}

func TestLoad_MirrorBinaryWinsConflict(t *testing.T) {
	s := newStore(t, true)
	write(t, s.binaryPath, idA)
	write(t, s.userPath, idB)
	assertLoads(t, s, idA)
	assertFile(t, s.binaryPath, idA)
	assertFile(t, s.userPath, idA)
}

func TestLoad_NoMirrorLeavesConflict(t *testing.T) {
	s := newStore(t, false)
	write(t, s.binaryPath, idA)
	write(t, s.userPath, idB)
	assertLoads(t, s, idA)
	assertFile(t, s.userPath, idB)
}

func TestLoad_MirrorSurvivesOneFailedWrite(t *testing.T) {
	s := newStore(t, true)
	s.binaryPath = unwritablePath(t)
	write(t, s.userPath, idA)
	assertLoads(t, s, idA)
}

func TestLoad_ReplacesInvalid(t *testing.T) {
	s := newStore(t, false)
	write(t, s.binaryPath, "not-a-uuid")
	id := mustLoad(t, s)
	assertFile(t, s.binaryPath, id)
}

func TestLoad_LeavesUnreadableAlone(t *testing.T) {
	s := newStore(t, true)
	if err := os.Mkdir(s.binaryPath, 0o755); err != nil {
		t.Fatal(err)
	}
	id := mustLoad(t, s)
	assertFile(t, s.userPath, id)
	if info, err := os.Stat(s.binaryPath); err != nil || !info.IsDir() {
		t.Fatalf("unreadable path was replaced: info=%v err=%v", info, err)
	}
}

func TestLoad_NothingWritable(t *testing.T) {
	s := store{binaryPath: unwritablePath(t), userPath: unwritablePath(t), mirror: true}
	id, err := s.load()
	if id != "" || err == nil {
		t.Fatalf("load returned (%q, %v), want an empty ID and an error", id, err)
	}
}

func TestLoad_NormalisesContents(t *testing.T) {
	s := newStore(t, false)
	write(t, s.binaryPath, "ABCDEF12-1111-4111-8111-111111111111\r\n")
	assertLoads(t, s, "abcdef12-1111-4111-8111-111111111111")
}

func TestLoad_EmptyUserPath(t *testing.T) {
	s := newStore(t, true)
	s.userPath = ""
	id := mustLoad(t, s)
	assertFile(t, s.binaryPath, id)
}

func TestLoad_ConcurrentStartsAgree(t *testing.T) {
	s := newStore(t, true)
	ids := make([]string, 20)
	errs := make([]error, len(ids))
	var wg sync.WaitGroup
	for i := range ids {
		wg.Go(func() { ids[i], errs[i] = s.load() })
	}
	wg.Wait()
	for i := range ids {
		if errs[i] != nil {
			t.Fatalf("load %d failed: %v", i, errs[i])
		}
		if ids[i] != ids[0] {
			t.Fatalf("load %d returned %q, but load 0 returned %q", i, ids[i], ids[0])
		}
	}
}
