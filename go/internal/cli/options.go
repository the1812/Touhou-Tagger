package cli

import (
	"fmt"
	"slices"

	"github.com/the1812/Touhou-Tagger/go/internal/config"
)

type Options struct {
	Settings      config.StoredSettings
	Lyric         bool
	Interactive   bool
	Cover         bool
	Debug         bool
	Batch         string
	BatchDepth    int
	NoInteractive bool
}

func newOptions(settings config.StoredSettings) Options {
	return Options{Settings: settings, Interactive: true, BatchDepth: 1}
}

func (options Options) runtime() config.RuntimeOptions {
	run := config.RuntimeOptions{
		StoredSettings: options.Settings, Interactive: options.Interactive, Cover: options.Cover,
	}
	run.LyricEnabled = options.Lyric
	return run
}

func (runner *Runner) searchableSourceIDs() []string {
	providers := runner.baseService.Sources().ListSearchableSources()
	ids := make([]string, len(providers))
	for index, provider := range providers {
		ids[index] = provider.ID()
	}
	return ids
}

func (runner *Runner) validateOptions() error {
	options := runner.options
	if options.BatchDepth < 1 {
		return fmt.Errorf("batch depth must be at least 1")
	}
	if err := config.ValidateSettings(options.Settings); err != nil {
		return err
	}
	if !slices.Contains(runner.searchableSourceIDs(), options.Settings.Source) {
		return fmt.Errorf("unsupported metadata source %q", options.Settings.Source)
	}
	return nil
}
