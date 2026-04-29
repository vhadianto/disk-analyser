package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
)

type Node struct {
	Name     string
	Path     string
	Size     int64
	IsDir    bool
	Children []*Node
	Parent   *Node
	Err      error
}

type Scanner struct {
	skipPaths map[string]bool
	workers   int

	queue chan *Node
	wg    sync.WaitGroup

	bytesScanned atomic.Int64
	filesScanned atomic.Int64
	dirsScanned  atomic.Int64
	currentPath  atomic.Pointer[string]
}

// defaultSkips: paths whose contents either duplicate firmlinked data,
// belong to other volumes, or aren't user-meaningful disk usage.
var defaultSkips = []string{
	"/System/Volumes",   // Data/Preboot/VM/etc — Data dup'd by firmlinks under /Users etc.
	"/Volumes",          // external mounts and boot-volume mirror
	"/dev",              // devices
	"/private/var/vm",   // swap files
	"/.Spotlight-V100",  // spotlight index
	"/.fseventsd",       // fsevents
	"/.DocumentRevisions-V100",
}

func NewScanner(workers int) *Scanner {
	skip := make(map[string]bool, len(defaultSkips))
	for _, p := range defaultSkips {
		skip[p] = true
	}
	return &Scanner{
		skipPaths: skip,
		workers:   workers,
		queue:     make(chan *Node, 16384),
	}
}

func (s *Scanner) Scan(rootPath string) *Node {
	abs, err := filepath.Abs(rootPath)
	if err != nil {
		abs = rootPath
	}
	root := &Node{
		Name:  abs,
		Path:  abs,
		IsDir: true,
	}

	s.wg.Add(1)
	s.enqueue(root)

	for i := 0; i < s.workers; i++ {
		go s.worker()
	}

	s.wg.Wait()
	close(s.queue)

	s.propagate(root)
	return root
}

func (s *Scanner) enqueue(node *Node) {
	select {
	case s.queue <- node:
	default:
		// Queue full — process inline to avoid blocking the producer.
		s.processDir(node)
		s.wg.Done()
	}
}

func (s *Scanner) worker() {
	for node := range s.queue {
		s.processDir(node)
		s.wg.Done()
	}
}

func (s *Scanner) processDir(node *Node) {
	s.dirsScanned.Add(1)
	cp := node.Path
	s.currentPath.Store(&cp)

	if s.skipPaths[node.Path] {
		return
	}

	entries, err := os.ReadDir(node.Path)
	if err != nil {
		node.Err = err
		return
	}

	for _, entry := range entries {
		full := filepath.Join(node.Path, entry.Name())

		// Don't follow symlinks.
		if entry.Type()&fs.ModeSymlink != 0 {
			continue
		}

		if entry.IsDir() {
			child := &Node{
				Name:   entry.Name(),
				Path:   full,
				IsDir:  true,
				Parent: node,
			}
			node.Children = append(node.Children, child)
			s.wg.Add(1)
			s.enqueue(child)
		} else {
			info, err := entry.Info()
			if err != nil {
				continue
			}
			size := info.Size()
			child := &Node{
				Name:   entry.Name(),
				Path:   full,
				Size:   size,
				IsDir:  false,
				Parent: node,
			}
			node.Children = append(node.Children, child)
			s.filesScanned.Add(1)
			s.bytesScanned.Add(size)
		}
	}
}

// propagate walks the tree post-order, summing dir sizes from their
// descendants and sorting children by size desc.
func (s *Scanner) propagate(node *Node) int64 {
	var total int64
	for _, c := range node.Children {
		if c.IsDir {
			total += s.propagate(c)
		} else {
			total += c.Size
		}
	}
	if node.IsDir {
		node.Size = total
	}
	sort.Slice(node.Children, func(i, j int) bool {
		return node.Children[i].Size > node.Children[j].Size
	})
	return node.Size
}

func (s *Scanner) Stats() (bytes, files, dirs int64, current string) {
	bytes = s.bytesScanned.Load()
	files = s.filesScanned.Load()
	dirs = s.dirsScanned.Load()
	if p := s.currentPath.Load(); p != nil {
		current = *p
	}
	return
}
