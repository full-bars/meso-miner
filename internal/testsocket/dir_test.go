package testsocket

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMakeDirFallsBackToConfiguredBase(t *testing.T) {
	base := t.TempDir()
	dir, err := makeDir(filepath.Join(base, "missing"), base)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if filepath.Dir(dir) != base {
		t.Fatalf("directory %q is not under configured base %q", dir, base)
	}
}
