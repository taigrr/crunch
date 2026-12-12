package scanner

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFindCrushDBs_WalkSkipOverrides(t *testing.T) {
	for _, test := range []struct {
		name        string
		skip        map[string]bool
		wantSkipped bool
	}{
		{name: "defaults", wantSkipped: true},
		{name: "empty map disables defaults", skip: map[string]bool{}},
		{name: "false entry does not skip", skip: map[string]bool{"node_modules": false}},
		{name: "explicit skip", skip: map[string]bool{"node_modules": true}, wantSkipped: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("CRUSH_GLOBAL_DATA", t.TempDir())
			skippedDir := filepath.Join(root, "node_modules")
			nestedDir := filepath.Join(skippedDir, "node_modules")
			if err := os.MkdirAll(nestedDir, 0o755); err != nil {
				t.Fatal(err)
			}
			database := filepath.Join(nestedDir, "crush.db")
			if err := os.WriteFile(database, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			var found, skipped []string
			got, err := FindCrushDBs(root, &Options{
				SkipDirs: test.skip,
				OnFound:  func(path string) { found = append(found, path) },
				OnSkip:   func(path string) { skipped = append(skipped, path) },
			})
			if err != nil {
				t.Fatal(err)
			}
			var wantFound, wantSkipped []string
			if test.wantSkipped {
				wantSkipped = []string{skippedDir}
			} else {
				wantFound = []string{database}
			}
			if !slices.Equal(got, wantFound) || !slices.Equal(found, wantFound) || !slices.Equal(skipped, wantSkipped) {
				t.Fatalf("databases = %v, found callbacks = %v, skipped callbacks = %v; want %v, %v", got, found, skipped, wantFound, wantSkipped)
			}
		})
	}
}

func TestFindCrushDBs_WalkDoesNotFollowDirectorySymlinks(t *testing.T) {
	root := t.TempDir()
	external := t.TempDir()
	t.Setenv("CRUSH_GLOBAL_DATA", t.TempDir())
	if err := os.WriteFile(filepath.Join(external, "crush.db"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{"external": external, "loop": root} {
		if err := os.Symlink(target, filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
	localDB := filepath.Join(root, "crush.db")
	if err := os.WriteFile(localDB, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var found []string
	got, err := FindCrushDBs(root, &Options{OnFound: func(path string) { found = append(found, path) }})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{localDB}
	if !slices.Equal(got, want) || !slices.Equal(found, want) {
		t.Fatalf("databases = %v, callbacks = %v; want only %v", got, found, want)
	}
}
