package usecase

import (
	"context"
	"io"
	"time"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

// LoadResult summarizes the outcome of a load operation.
type LoadResult struct {
	Entries  []domain.LogEntry
	Sources  []string
	Warnings []domain.LoadWarning
	Duration time.Duration
}

// LoadUseCase orchestrates discovering and loading logs from a repository.
type LoadUseCase struct {
	repo domain.LogSourceRepository
}

// NewLoadUseCase constructs a LoadUseCase.
func NewLoadUseCase(repo domain.LogSourceRepository) *LoadUseCase {
	return &LoadUseCase{repo: repo}
}

// LoadPaths discovers sources and loads log entries from files or directories.
func (uc *LoadUseCase) LoadPaths(ctx context.Context, paths []string, opts domain.LoadOptions) (LoadResult, error) {
	start := time.Now()
	sources, err := uc.repo.Discover(ctx, paths, opts)
	if err != nil {
		return LoadResult{}, err
	}
	entries, warnings, err := uc.repo.Load(ctx, paths, opts)
	if err != nil {
		return LoadResult{Sources: sources, Warnings: warnings, Duration: time.Since(start)}, err
	}
	return LoadResult{
		Entries:  entries,
		Sources:  sources,
		Warnings: warnings,
		Duration: time.Since(start),
	}, nil
}

// LoadStdin loads log entries from an io.Reader (typically os.Stdin).
func (uc *LoadUseCase) LoadStdin(ctx context.Context, r io.Reader) (LoadResult, error) {
	start := time.Now()
	entries, err := uc.repo.LoadReader(ctx, "stdin", r)
	if err != nil {
		return LoadResult{}, err
	}
	return LoadResult{
		Entries:  entries,
		Sources:  []string{"stdin"},
		Duration: time.Since(start),
	}, nil
}
