package source

import (
	"bytes"
	"compress/gzip"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/infrastructure/parser"
)

func TestFileSystemSourceDiscoverAndLoad(t *testing.T) {
	dir := t.TempDir()
	subDir := filepath.Join(dir, "sub")
	gitDir := filepath.Join(dir, ".git")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}

	writeText := func(path, content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	writeText(filepath.Join(dir, "a.log"), "2026-12-30 10:00:00 [INFO] root log\n")
	writeText(filepath.Join(subDir, "b.log"), "2026-12-30 10:01:00 [ERROR] nested log\n")
	writeText(filepath.Join(subDir, "c.txt"), "2026-12-30 10:02:00 [WARN] text file\n")
	writeText(filepath.Join(gitDir, "ignored.log"), "should be skipped\n")
	writeText(filepath.Join(dir, "empty.log"), "")
	if err := os.WriteFile(filepath.Join(dir, "binary.dat"), []byte{0x00, 0x01, 0x02}, 0o644); err != nil {
		t.Fatal(err)
	}

	// Write gzipped log file.
	var gzBuf bytes.Buffer
	gzw := gzip.NewWriter(&gzBuf)
	_, _ = gzw.Write([]byte(`{"level":"ERROR","msg":"from gzip"}` + "\n"))
	_ = gzw.Close()
	if err := os.WriteFile(filepath.Join(dir, "archive.log.gz"), gzBuf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	src := NewFileSystemSource(parser.NewCompositeParser())
	ctx := context.Background()

	// Recursive discovery skips .git, empty, and binary.
	files, err := src.Discover(ctx, []string{dir}, domain.LoadOptions{Recursive: true})
	if err != nil {
		t.Fatalf("Discover recursive error: %v", err)
	}
	if len(files) != 4 {
		t.Fatalf("expected 4 files, got %d: %v", len(files), files)
	}

	// Non-recursive skips subDir.
	nonRec, err := src.Discover(ctx, []string{dir}, domain.LoadOptions{Recursive: false})
	if err != nil {
		t.Fatalf("Discover non-recursive error: %v", err)
	}
	if len(nonRec) != 2 {
		t.Fatalf("expected 2 top-level files, got %d: %v", len(nonRec), nonRec)
	}

	// Glob filter.
	globbed, err := src.Discover(ctx, []string{dir}, domain.LoadOptions{Recursive: true, Glob: "*.log"})
	if err != nil {
		t.Fatalf("Discover glob error: %v", err)
	}
	if len(globbed) != 2 {
		t.Fatalf("expected 2 *.log files, got %d: %v", len(globbed), globbed)
	}

	entries, warnings, err := src.Load(ctx, []string{dir}, domain.LoadOptions{Recursive: true})
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if len(entries) != 4 {
		t.Fatalf("expected 4 entries, got %d", len(entries))
	}
}

func TestFileSystemSourceLongLineAndReader(t *testing.T) {
	src := NewFileSystemSource(parser.NewCompositeParser())
	longMsg := strings.Repeat("x", 150_000)
	input := `{"level":"INFO","msg":"` + longMsg + `"}` + "\n"

	entries, err := src.LoadReader(context.Background(), "stdin", strings.NewReader(input))
	if err != nil {
		t.Fatalf("LoadReader long line error: %v", err)
	}
	if len(entries) != 1 || len(entries[0].Message) != 150_000 {
		t.Fatalf("unexpected long line parse result: len=%d msgLen=%d", len(entries), len(entries[0].Message))
	}
}
