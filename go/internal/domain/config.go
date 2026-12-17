package domain

const (
	DefaultMetadataSeparator = " / "
	THBWikiSource            = "thb-wiki"
	DefaultMetadataSource    = THBWikiSource
	LocalJSONSource          = "local-json"
)

type LyricType string

const (
	LyricOriginal   LyricType = "original"
	LyricTranslated LyricType = "translated"
	LyricMixed      LyricType = "mixed"
)

type LyricOutput string

const (
	LyricMetadata LyricOutput = "metadata"
	LyricLRC      LyricOutput = "lrc"
)

type LyricConfig struct {
	Type                 LyricType   `json:"type"`
	Output               LyricOutput `json:"output"`
	Time                 bool        `json:"time"`
	TranslationSeparator string      `json:"translationSeparator"`
	MaxCacheSize         int         `json:"maxCacheSize"`
}

type MetadataOptions struct {
	Source                  string  `json:"source"`
	CommentLanguage         string  `json:"commentLanguage"`
	CoverCompressSize       float64 `json:"coverCompressSize"`
	CoverCompressResolution int     `json:"coverCompressResolution"`
	Separator               string  `json:"separator"`
	Timeout                 int     `json:"timeout"`
	Retry                   int     `json:"retry"`
}

type MetadataConfig struct {
	MetadataOptions
	Lyric *LyricConfig
}

func (config MetadataConfig) Clone() MetadataConfig {
	if config.Lyric != nil {
		lyric := *config.Lyric
		config.Lyric = &lyric
	}
	return config
}

func DefaultMetadataConfig() MetadataConfig {
	return MetadataConfig{MetadataOptions: MetadataOptions{
		Source:                  DefaultMetadataSource,
		CommentLanguage:         "eng",
		CoverCompressSize:       0,
		CoverCompressResolution: 0,
		Separator:               DefaultMetadataSeparator,
		Timeout:                 30,
		Retry:                   3,
	}}
}

func DefaultLyricConfig() LyricConfig {
	return LyricConfig{
		Type:                 LyricOriginal,
		Output:               LyricMetadata,
		Time:                 true,
		TranslationSeparator: " // ",
		MaxCacheSize:         16,
	}
}

type CoverOptions struct {
	MaxDimension int
}
