package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/the1812/Touhou-Tagger/go/internal/domain"
)

func Path() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve user home: %w", err)
	}
	switch runtime.GOOS {
	case "windows":
		base := os.Getenv("APPDATA")
		if base == "" {
			base = filepath.Join(home, "AppData", "Roaming")
		}
		return filepath.Join(base, "Touhou Tagger", "config.json"), nil
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "Touhou Tagger", "config.json"), nil
	default:
		base := os.Getenv("XDG_CONFIG_HOME")
		if base == "" {
			base = filepath.Join(home, ".config")
		}
		return filepath.Join(base, "touhou-tagger", "config.json"), nil
	}
}

type StoredSettings struct {
	domain.MetadataOptions
	Lyric        domain.LyricConfig `json:"lyric"`
	LyricEnabled bool               `json:"lyricEnabled"`
}

func DefaultSettings() StoredSettings {
	return StoredSettings{
		MetadataOptions: domain.DefaultMetadataConfig().MetadataOptions,
		Lyric:           domain.DefaultLyricConfig(),
	}
}

func (settings StoredSettings) Metadata() domain.MetadataConfig {
	value := domain.MetadataConfig{MetadataOptions: settings.MetadataOptions}
	if settings.LyricEnabled {
		value.Lyric = &settings.Lyric
	}
	return value
}

func readSettings(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		home, homeErr := os.UserHomeDir()
		if homeErr != nil {
			return nil, fmt.Errorf("resolve legacy config path: %w", homeErr)
		}
		data, err = os.ReadFile(filepath.Join(home, ".thtag.json"))
	}
	if errors.Is(err, os.ErrNotExist) {
		return []byte("{}"), nil
	}
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	return data, nil
}

func Load() (StoredSettings, error) {
	settings := DefaultSettings()
	path, err := Path()
	if err != nil {
		return settings, err
	}
	data, err := readSettings(path)
	if err != nil {
		return settings, err
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		return settings, &domain.ParseError{Kind: domain.ConfigData, Err: fmt.Errorf("parse config: %w", err)}
	}
	applyDefaults(&settings)
	return settings, nil
}

func Save(value StoredSettings) error {
	path, err := Path()
	if err != nil {
		return err
	}
	previous, err := readSettings(path)
	if err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(previous, &fields); err != nil {
		return &domain.ParseError{Kind: domain.ConfigData, Err: fmt.Errorf("parse config: %w", err)}
	}
	if fields == nil {
		fields = make(map[string]json.RawMessage)
	}
	previousLyric := fields["lyric"]
	if err := mergeSettings(&fields, value); err != nil {
		return err
	}
	if len(previousLyric) > 0 && string(bytes.TrimSpace(previousLyric)) != "null" {
		var lyric map[string]json.RawMessage
		if err := json.Unmarshal(previousLyric, &lyric); err != nil {
			return &domain.ParseError{Kind: domain.ConfigData, Err: fmt.Errorf("parse lyric settings: %w", err)}
		}
		if err := mergeSettings(&lyric, value.Lyric); err != nil {
			return err
		}
		fields["lyric"], err = json.Marshal(lyric)
		if err != nil {
			return fmt.Errorf("encode lyric settings: %w", err)
		}
	}
	data, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	return writeSettingsFile(path, data)
}

func Reset() (StoredSettings, error) {
	path, err := Path()
	if err != nil {
		return StoredSettings{}, err
	}
	value := DefaultSettings()
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return StoredSettings{}, fmt.Errorf("encode config: %w", err)
	}
	if err := writeSettingsFile(path, data); err != nil {
		return StoredSettings{}, err
	}
	return value, nil
}

func writeSettingsFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

func mergeSettings(fields *map[string]json.RawMessage, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	return json.Unmarshal(data, fields)
}

func applyDefaults(value *StoredSettings) {
	defaults := DefaultSettings()
	if value.Source == "" {
		value.Source = defaults.Source
	}
	if value.CommentLanguage == "" {
		value.CommentLanguage = defaults.CommentLanguage
	}
	if value.Separator == "" {
		value.Separator = defaults.Separator
	}
	if value.Timeout <= 0 {
		value.Timeout = defaults.Timeout
	}
	if value.Retry < 0 {
		value.Retry = defaults.Retry
	}
	if value.Lyric.Type == "" {
		value.Lyric.Type = defaults.Lyric.Type
	}
	if value.Lyric.Output == "" {
		value.Lyric.Output = defaults.Lyric.Output
	}
	if value.Lyric.TranslationSeparator == "" {
		value.Lyric.TranslationSeparator = defaults.Lyric.TranslationSeparator
	}
	if value.Lyric.MaxCacheSize <= 0 {
		value.Lyric.MaxCacheSize = defaults.Lyric.MaxCacheSize
	}
}

func ValidateSettings(value StoredSettings) error {
	if len(value.CommentLanguage) != 3 {
		return fmt.Errorf("comment language must be a three-letter ISO-639-2 code")
	}
	if value.CoverCompressSize < 0 || value.CoverCompressResolution < 0 {
		return fmt.Errorf("cover compression limits must not be negative")
	}
	if strings.TrimSpace(value.Separator) == "" {
		return fmt.Errorf("metadata separator must not be empty")
	}
	if value.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}
	if value.Retry < 0 {
		return fmt.Errorf("retry must not be negative")
	}
	if value.Lyric.Type != domain.LyricOriginal &&
		value.Lyric.Type != domain.LyricTranslated &&
		value.Lyric.Type != domain.LyricMixed {
		return fmt.Errorf("unsupported lyric type %q", value.Lyric.Type)
	}
	if value.Lyric.Output != domain.LyricMetadata && value.Lyric.Output != domain.LyricLRC {
		return fmt.Errorf("unsupported lyric output %q", value.Lyric.Output)
	}
	if value.Lyric.MaxCacheSize <= 0 {
		return fmt.Errorf("lyric cache size must be positive")
	}
	if strings.TrimSpace(value.Lyric.TranslationSeparator) == "" {
		return fmt.Errorf("lyric translation separator must not be empty")
	}
	return nil
}
