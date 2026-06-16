package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "mchunk:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("mchunk", flag.ContinueOnError)
	flags.SetOutput(stderr)
	maxChars := flags.Int("max-chars", 1500, "character budget per chunk")
	exts := flags.String("ext", ".md,.markdown", "comma separated file extensions")
	out := flags.String("out", "", "write JSONL here instead of stdout")
	quiet := flags.Bool("quiet", false, "suppress the stderr summary")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: mchunk [flags] path [path...]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *maxChars <= 0 {
		return ErrMaxChars
	}
	roots := flags.Args()
	if len(roots) == 0 {
		flags.Usage()
		return errors.New("no input paths")
	}
	files, err := collect(roots, parseExts(*exts))
	if err != nil {
		return err
	}
	sink := stdout
	if *out != "" {
		handle, err := os.Create(*out)
		if err != nil {
			return err
		}
		defer handle.Close()
		sink = handle
	}
	w := bufio.NewWriter(sink)
	enc := json.NewEncoder(w)
	total := 0
	for _, name := range files {
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		chunks, err := ChunkFile(name, string(data), *maxChars)
		if err != nil {
			return err
		}
		for _, c := range chunks {
			if err := enc.Encode(c); err != nil {
				return err
			}
		}
		total += len(chunks)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if !*quiet {
		fmt.Fprintf(stderr, "%d chunks from %d files\n", total, len(files))
	}
	return nil
}

func parseExts(raw string) map[string]bool {
	set := make(map[string]bool)
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if !strings.HasPrefix(part, ".") {
			part = "." + part
		}
		set[strings.ToLower(part)] = true
	}
	return set
}

func collect(roots []string, exts map[string]bool) ([]string, error) {
	var files []string
	for _, root := range roots {
		info, err := os.Stat(root)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			files = append(files, root)
			continue
		}
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if path != root && strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if exts[strings.ToLower(filepath.Ext(path))] {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(files)
	return files, nil
}
