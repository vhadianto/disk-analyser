package main

import (
	"os"
	"path/filepath"
	"testing"
)

// makeTree creates a small fixture under t.TempDir():
//
//	root/
//	  a.txt        (10 bytes)
//	  sub/
//	    b.txt      (100 bytes)
//	    deep/
//	      c.txt    (1000 bytes)
//	  empty/
//
// Total bytes: 1110.
func makeTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	mustWrite := func(path string, n int) {
		if err := os.WriteFile(path, make([]byte, n), 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}
	mustMkdir := func(path string) {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", path, err)
		}
	}

	mustWrite(filepath.Join(root, "a.txt"), 10)
	mustMkdir(filepath.Join(root, "sub", "deep"))
	mustWrite(filepath.Join(root, "sub", "b.txt"), 100)
	mustWrite(filepath.Join(root, "sub", "deep", "c.txt"), 1000)
	mustMkdir(filepath.Join(root, "empty"))

	return root
}

func TestScannerSizesAndSort(t *testing.T) {
	root := makeTree(t)

	s := NewScanner(4)
	tree := s.Scan(root)

	if tree.Size != 1110 {
		t.Fatalf("root size = %d, want 1110", tree.Size)
	}
	if !tree.IsDir {
		t.Fatal("root should be marked as directory")
	}

	// Children must be sorted by size desc: sub (1100), a.txt (10), empty (0).
	if got := len(tree.Children); got != 3 {
		t.Fatalf("root has %d children, want 3", got)
	}
	want := []string{"sub", "a.txt", "empty"}
	for i, name := range want {
		if tree.Children[i].Name != name {
			t.Errorf("child[%d] = %q, want %q (sort by size desc broken?)",
				i, tree.Children[i].Name, name)
		}
	}

	// Recursive size propagation.
	sub := tree.Children[0]
	if sub.Size != 1100 {
		t.Errorf("sub size = %d, want 1100", sub.Size)
	}
	deep := sub.Children[0]
	if deep.Name != "deep" || deep.Size != 1000 {
		t.Errorf("deep = (%q, %d), want (\"deep\", 1000)", deep.Name, deep.Size)
	}
}

func TestScannerSkipsSymlinks(t *testing.T) {
	root := makeTree(t)

	// Symlink that, if followed, would create a loop and inflate size.
	if err := os.Symlink(root, filepath.Join(root, "loop")); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	s := NewScanner(4)
	tree := s.Scan(root)

	if tree.Size != 1110 {
		t.Fatalf("size with symlink = %d, want 1110 (symlink should not be followed)", tree.Size)
	}
}

func TestScannerHandlesUnreadableDir(t *testing.T) {
	root := t.TempDir()
	bad := filepath.Join(root, "locked")
	if err := os.Mkdir(bad, 0o000); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(bad, 0o755) })

	s := NewScanner(2)
	tree := s.Scan(root)

	// We expect the unreadable dir to be present as a child with Err set,
	// not to crash the scan.
	if len(tree.Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(tree.Children))
	}
	if tree.Children[0].Err == nil {
		t.Error("expected unreadable dir to record an error")
	}
}
