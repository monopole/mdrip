package test

import (
	"testing"

	"github.com/monopole/mdrip/v2/internal/loader"
	"github.com/monopole/mdrip/v2/internal/parsren/usegold"
	"github.com/spf13/afero"
)

func TestNoMarkdownFiles(t *testing.T) {
	fs := afero.NewMemMapFs()
	if err := fs.Mkdir("empty", 0755); err != nil {
		t.Fatal(err)
	}
	if err := fs.Mkdir("other", 0755); err != nil {
		t.Fatal(err)
	}
	if err := afero.WriteFile(fs, "other/notes.txt", []byte("plain text"), 0644); err != nil {
		t.Fatal(err)
	}
	ldr := loader.New(fs, loader.IsMarkDownFile, loader.InNotIgnorableFolder)
	for _, args := range [][]string{{"empty"}, {"other"}, {"empty", "other"}} {
		cmd := NewCommand(ldr, usegold.NewGParser())
		if err := cmd.RunE(cmd, args); err != nil {
			t.Errorf("test %v: %v", args, err)
		}
	}
}

func TestMissingFolder(t *testing.T) {
	ldr := loader.New(afero.NewMemMapFs(), loader.IsMarkDownFile, loader.InNotIgnorableFolder)
	cmd := NewCommand(ldr, usegold.NewGParser())
	if err := cmd.RunE(cmd, []string{"missing"}); err == nil {
		t.Fatal("expected a loading error for a missing folder")
	}
}
