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
// the preferred base is /tmp, with the system temp folder as a fallback. On
// Windows it uses the system temp folder, which is short on the CI runners.
func Dir(t testing.TB) string {
	t.Helper()
	base := "/tmp"
	if runtime.GOOS == "windows" {
		base = ""
	}
	dir, err := makeDir(base, os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

func makeDir(preferred, configured string) (string, error) {
	dir, err := os.MkdirTemp(preferred, "ut")
	if err != nil && preferred != "" && preferred != configured {
		return os.MkdirTemp(configured, "ut")
	}
	return dir, err
}
