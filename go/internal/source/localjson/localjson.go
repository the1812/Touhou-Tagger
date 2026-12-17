package localjson

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tailscale/hujson"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
	"github.com/the1812/Touhou-Tagger/go/internal/source"
)

type Source struct{}

func (Source) ID() string   { return domain.LocalJSONSource }
func (Source) Name() string { return "本地 metadata.json" }

func (Source) GetMetadata(
	ctx context.Context,
	id string,
	options source.FetchOptions,
) ([]domain.Metadata, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(id)
	if err != nil {
		return nil, fmt.Errorf("read local metadata %q: %w", id, err)
	}
	if strings.EqualFold(filepath.Ext(id), ".jsonc") {
		data, err = hujson.Standardize(data)
		if err != nil {
			return nil, &domain.ParseError{Kind: domain.MetadataData, Err: fmt.Errorf("parse local JSONC %q: %w", id, err)}
		}
	}
	var metadata []domain.Metadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, &domain.ParseError{Kind: domain.MetadataData, Err: fmt.Errorf("parse local metadata %q: %w", id, err)}
	}
	return domain.ExpandMetadata(metadata, options.Cover), nil
}
