package cli

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/the1812/Touhou-Tagger/go/internal/application"
	"github.com/the1812/Touhou-Tagger/go/internal/config"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
)

type BuildInfo struct {
	Version string
	Commit  string
	Date    string
}

type Runner struct {
	terminal
	build         BuildInfo
	options       Options
	defaultSource string
	baseService   *application.Service
}

func (runner *Runner) prepareRun() error {
	if err := runner.validateOptions(); err != nil {
		return err
	}
	return config.Save(runner.options.Settings)
}

func (runner *Runner) runDirectories(ctx context.Context, run func(context.Context, string, bool) error) error {
	if runner.options.Batch == "" {
		directory, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("resolve working directory: %w", err)
		}
		return run(ctx, directory, false)
	}
	service := runner.baseService.With(runner.options.runtime().Metadata(), runner.reportProgress)
	entries, err := service.ScanBatch(ctx, runner.options.Batch, runner.options.BatchDepth)
	if err != nil {
		return err
	}
	results := service.RunBatch(ctx, entries, func(ctx context.Context, entry domain.BatchScanEntry) error {
		return run(ctx, entry.Directory, true)
	})
	var failures []error
	for _, result := range results {
		if result.Err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", result.Entry.Directory, result.Err))
		}
	}
	if len(failures) > 0 {
		return fmt.Errorf("%d batch albums failed: %w", len(failures), errors.Join(failures...))
	}
	return nil
}

func (runner *Runner) reportProgress(event domain.ProgressEvent) error {
	return runner.terminal.reportProgress(event, runner.options.Debug)
}
