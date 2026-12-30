package cli

import (
	"bufio"
	"context"
	"os"

	"github.com/the1812/Touhou-Tagger/go/internal/bootstrap"
	"github.com/the1812/Touhou-Tagger/go/internal/imagecodec"
)

func Execute(ctx context.Context, args []string, build BuildInfo) error {
	baseService, err := bootstrap.NewService(bootstrap.Options{CoverProcessor: imagecodec.New()})
	if err != nil {
		return err
	}
	runner := &Runner{
		terminal:    terminal{input: bufio.NewReader(os.Stdin), output: os.Stdout, errors: os.Stderr},
		build:       build,
		baseService: baseService,
	}
	command, err := runner.command(ctx)
	if err != nil {
		return err
	}
	command.SetArgs(normalizeArgs(args, command))
	return command.ExecuteContext(ctx)
}
