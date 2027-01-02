package cmn

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestRotatingWriterKeepsCurrentPlusBackups(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "running.log")
	w := &rotatingWriter{fileName: name, maxSize: 100, keep: 3}
	if err := w.open(); err != nil {
		t.Fatal(err)
	}
	line := []byte(strings.Repeat("x", 40) + "\n")
	for i := 0; i < 30; i++ {
		if _, err := w.Write(line); err != nil {
			t.Fatal(err)
		}
	}
	for _, suffix := range []string{"", ".1", ".2", ".3"} {
		if _, err := os.Stat(name + suffix); err != nil {
			t.Errorf("expected %s to exist: %v", name+suffix, err)
		}
	}
	if _, err := os.Stat(name + ".4"); !os.IsNotExist(err) {
		t.Errorf("backup .4 must not exist (keep=3 backups)")
	}
}

func TestRotatingWriterConcurrent(t *testing.T) {
	dir := t.TempDir()
	w := &rotatingWriter{fileName: filepath.Join(dir, "running.log"), maxSize: 4096, keep: 2}
	if err := w.open(); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_, _ = w.Write([]byte("concurrent log line\n"))
				_ = w.Sync()
			}
		}()
	}
	wg.Wait()
}
