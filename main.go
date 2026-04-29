package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	workers := flag.Int("c", runtime.NumCPU()*4, "concurrent scan workers")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: %s [flags] [path]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Scans the given path (default \"/\") and opens an interactive\n")
		fmt.Fprintf(os.Stderr, "tree browser sorted by size.\n\n")
		fmt.Fprintf(os.Stderr, "Note: scanning / fully requires sudo for unrestricted directories.\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}

	root := flag.Arg(0)
	if root == "" {
		root = "/"
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "resolve path:", err)
		os.Exit(1)
	}
	if _, err := os.Stat(abs); err != nil {
		fmt.Fprintln(os.Stderr, "stat root:", err)
		os.Exit(1)
	}

	scanner := NewScanner(*workers)

	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(150 * time.Millisecond)
		defer ticker.Stop()
		render := func() {
			b, f, d, cur := scanner.Stats()
			if len(cur) > 60 {
				cur = "…" + cur[len(cur)-59:]
			}
			fmt.Fprintf(os.Stderr, "\r\033[2K%10s  files=%-7d dirs=%-6d  %s",
				formatSize(b), f, d, cur)
		}
		for {
			select {
			case <-stop:
				render()
				fmt.Fprintln(os.Stderr)
				return
			case <-ticker.C:
				render()
			}
		}
	}()

	fmt.Fprintf(os.Stderr, "Scanning %s …\n", abs)
	tree := scanner.Scan(abs)
	close(stop)
	<-done

	fmt.Fprintf(os.Stderr, "Total: %s across %d files, %d dirs.\n\n",
		formatSize(tree.Size),
		scanner.filesScanned.Load(),
		scanner.dirsScanned.Load())

	if err := RunTUI(tree); err != nil {
		fmt.Fprintln(os.Stderr, "tui:", err)
		os.Exit(1)
	}
}
