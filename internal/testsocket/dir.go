// Package testsocket supplies short temporary directories for socket tests.
package testsocket

import (
	"os"
	"runtime"
	"testing"
)

// Dir returns a short temporary directory for a Unix socket. An AF_UNIX path
// is limited to about 108 bytes on every platform, Windows included, so the
// directory must not carry the test's name the way t.TempDir() does. On Unix
// the base is /tmp, so the path does not depend on TMPDIR. On Windows it is the
// system temp folder, which is short on the CI runners.
func Dir(t testing.TB) string {
	t.Helper()
	base := "/tmp"
	if runtime.GOOS == "windows" {
		base = ""
	}
	dir, err := os.MkdirTemp(base, "ut")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}
