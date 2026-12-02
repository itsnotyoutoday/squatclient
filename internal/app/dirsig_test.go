package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDirSigNoticesChangesByStatOnly(t *testing.T) {
	d := t.TempDir()
	empty := dirSig(d)
	f := filepath.Join(d, "a.json")
	if err := os.WriteFile(f, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	one := dirSig(d)
	if one == empty {
		t.Fatal("a new file must change the signature")
	}
	if dirSig(d) != one {
		t.Fatal("an unchanged folder keeps its signature")
	}
	if err := os.WriteFile(f, []byte(`{"x":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if dirSig(d) == one {
		t.Fatal("an edited file must change the signature")
	}
	sub := filepath.Join(d, "dark")
	_ = os.Mkdir(sub, 0o755)
	before := dirSig(d)
	_ = os.WriteFile(filepath.Join(sub, "theme.json"), []byte("{}"), 0o644)
	later := time.Now().Add(time.Second)
	_ = os.Chtimes(filepath.Join(sub, "theme.json"), later, later)
	if dirSig(d) == before {
		t.Fatal("a file one level down (<id>/theme.json) must change the signature")
	}
	if dirSig(filepath.Join(d, "missing")) == "" {
		t.Fatal("a missing folder has its own signature")
	}
}
