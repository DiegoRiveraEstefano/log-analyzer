package source

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

// FileSystemSource implements domain.LogSourceRepository for files, folders, .gz archives, and readers.
type FileSystemSource struct {
	parser domain.LogParser
}

// NewFileSystemSource constructs a FileSystemSource backed by the provided parser.
func NewFileSystemSource(parser domain.LogParser) *FileSystemSource {
	return &FileSystemSource{parser: parser}
}

// Discover resolves paths (files and directories) into a sorted, deduplicated list of readable log files.
func (s *FileSystemSource) Discover(ctx context.Context, paths []string, opts domain.LoadOptions) ([]string, error) {
	if len(paths) == 0 {
		return nil, errors.New("no input paths provided")
	}

	seen := make(map[string]struct{})
	var files []string

	for _, rawPath := range paths {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if rawPath == "-" {
			if _, exists := seen["-"]; !exists {
				seen["-"] = struct{}{}
				files = append(files, "-")
			}
			continue
		}

		info, err := os.Stat(rawPath)
		if err != nil {
			return nil, fmt.Errorf("stat %s: %w", rawPath, err)
		}

		if !info.IsDir() {
			clean := filepath.Clean(rawPath)
			if _, exists := seen[clean]; !exists {
				seen[clean] = struct{}{}
				files = append(files, clean)
			}
			continue
		}

		rootClean := filepath.Clean(rawPath)
		err = filepath.WalkDir(rootClean, func(p string, d fs.DirEntry, walkErr error) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				if p == rootClean {
					return nil
				}
				name := d.Name()
				if name == ".git" || name == "node_modules" || !opts.Recursive {
					return fs.SkipDir
				}
				return nil
			}
			if opts.Glob != "" {
				matched, matchErr := filepath.Match(opts.Glob, d.Name())
				if matchErr != nil {
					return fmt.Errorf("invalid glob %q: %w", opts.Glob, matchErr)
				}
				if !matched {
					return nil
				}
			}

			fi, infoErr := d.Info()
			if infoErr != nil || fi.Size() == 0 {
				return nil
			}
			if !strings.HasSuffix(strings.ToLower(p), ".gz") && isBinaryFile(p) {
				return nil
			}

			clean := filepath.Clean(p)
			if _, exists := seen[clean]; !exists {
				seen[clean] = struct{}{}
				files = append(files, clean)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("walk %s: %w", rawPath, err)
		}
	}

	sort.Strings(files)
	return files, nil
}

// Load discovers and parses entries from all given files/directories.
func (s *FileSystemSource) Load(ctx context.Context, paths []string, opts domain.LoadOptions) ([]domain.LogEntry, []domain.LoadWarning, error) {
	files, err := s.Discover(ctx, paths, opts)
	if err != nil {
		return nil, nil, err
	}
	if len(files) == 0 {
		return nil, nil, errors.New("no readable log files found")
	}

	var entries []domain.LogEntry
	var warnings []domain.LoadWarning
	succeeded := 0
	nextID := 1

	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return nil, warnings, err
		}
		if file == "-" {
			continue
		}

		fileEntries, loadErr := s.loadFile(ctx, file)
		if loadErr != nil {
			warnings = append(warnings, domain.LoadWarning{Source: file, Err: loadErr})
			continue
		}
		succeeded++
		for i := range fileEntries {
			fileEntries[i].ID = nextID
			nextID++
		}
		entries = append(entries, fileEntries...)
	}

	if succeeded == 0 && len(warnings) > 0 {
		return nil, warnings, fmt.Errorf("failed to read any log file: %w", warnings[0].Err)
	}

	return entries, warnings, nil
}

// LoadReader reads and parses log entries line-by-line from an arbitrary io.Reader.
func (s *FileSystemSource) LoadReader(ctx context.Context, sourceName string, r io.Reader) ([]domain.LogEntry, error) {
	reader := bufio.NewReader(r)
	var entries []domain.LogEntry
	lineNum := 0
	id := 1

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		line, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("read %s line %d: %w", sourceName, lineNum+1, err)
		}

		if len(line) > 0 {
			lineNum++
			cleaned := strings.TrimRight(line, "\r\n")
			if strings.TrimSpace(cleaned) != "" {
				entry, _ := s.parser.Parse(cleaned)
				entry.ID = id
				entry.Source = sourceName
				entry.LineNumber = lineNum
				if entry.Fields == nil {
					entry.Fields = map[string]any{}
				}
				entries = append(entries, *entry)
				id++
			}
		}

		if errors.Is(err, io.EOF) {
			break
		}
	}

	return entries, nil
}

func (s *FileSystemSource) loadFile(ctx context.Context, path string) ([]domain.LogEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var r io.Reader = f
	if strings.HasSuffix(strings.ToLower(path), ".gz") {
		gzr, gzErr := gzip.NewReader(f)
		if gzErr != nil {
			return nil, fmt.Errorf("open gzip %s: %w", path, gzErr)
		}
		defer gzr.Close()
		r = gzr
	}

	return s.LoadReader(ctx, path, r)
}

func isBinaryFile(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if n == 0 || (err != nil && !errors.Is(err, io.EOF)) {
		return false
	}
	return bytes.IndexByte(buf[:n], 0) >= 0
}
