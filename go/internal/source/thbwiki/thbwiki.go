package thbwiki

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/go-resty/resty/v2"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
	"github.com/the1812/Touhou-Tagger/go/internal/source"
)

type Source struct {
	client *resty.Client
	base   *url.URL
	lyrics *lyricsService
}

type parseResponse struct {
	Parse struct {
		Text string `json:"text"`
	} `json:"parse"`
	Error *struct {
		Code string `json:"code"`
		Info string `json:"info"`
	} `json:"error"`
}

func (*Source) ID() string   { return domain.THBWikiSource }
func (*Source) Name() string { return "THBWiki" }

func New(client *http.Client, base string) (*Source, error) {
	parsed, err := url.Parse(base)
	if err != nil {
		return nil, fmt.Errorf("parse THBWiki base URL: %w", err)
	}
	instance := &Source{client: source.NewHTTPClient(client), base: parsed}
	instance.lyrics = newLyricsService(instance)
	return instance, nil
}

func (thbWiki *Source) SetLyricsCache(cache *LyricsCache) {
	thbWiki.lyrics.cache = cache
}

func (thbWiki *Source) SearchCandidates(
	ctx context.Context,
	query string,
	options source.SearchOptions,
) ([]domain.AlbumCandidate, error) {
	endpoint := thbWiki.apiEndpoint()
	parameters := endpoint.Query()
	parameters.Set("action", "opensearch")
	parameters.Set("format", "json")
	parameters.Set("formatversion", "2")
	parameters.Set("search", query)
	parameters.Set("limit", fmt.Sprint(source.MaxSearchCount))
	parameters.Set("suggest", "true")
	endpoint.RawQuery = parameters.Encode()
	var response []json.RawMessage
	if _, err := thbWiki.client.R().SetContext(ctx).SetResult(&response).
		ForceContentType("application/json").Get(endpoint.String()); err != nil {
		return nil, fmt.Errorf("search THBWiki: %w", err)
	}
	if len(response) < 2 {
		return []domain.AlbumCandidate{}, nil
	}
	var names []string
	if err := json.Unmarshal(response[1], &names); err != nil {
		return nil, &domain.ParseError{Kind: domain.RemoteResponse, Err: fmt.Errorf("decode THBWiki search names: %w", err)}
	}
	candidates := make([]domain.AlbumCandidate, 0, len(names))
	for _, name := range names {
		if strings.HasPrefix(name, "歌词:") {
			continue
		}
		candidates = append(candidates, domain.AlbumCandidate{
			ID: name, Name: name, Source: thbWiki.ID(),
		})
	}
	if len(candidates) > 0 {
		if err := thbWiki.loadSearchDetails(ctx, candidates, options); err != nil {
			return nil, err
		}
	}
	return candidates, nil
}

func (thbWiki *Source) GetMetadata(
	ctx context.Context,
	id string,
	options source.FetchOptions,
) ([]domain.Metadata, error) {
	endpoint := thbWiki.apiEndpoint()
	parameters := endpoint.Query()
	parameters.Set("action", "parse")
	parameters.Set("format", "json")
	parameters.Set("formatversion", "2")
	parameters.Set("page", id)
	parameters.Set("prop", "text")
	endpoint.RawQuery = parameters.Encode()
	var response parseResponse
	if _, err := thbWiki.client.R().SetContext(ctx).SetResult(&response).
		ForceContentType("application/json").Get(endpoint.String()); err != nil {
		return nil, fmt.Errorf("fetch THBWiki album %q: %w", id, err)
	}
	if response.Error != nil {
		return nil, &domain.ParseError{Kind: domain.RemoteResponse, Err: fmt.Errorf("THBWiki parse error %s: %s", response.Error.Code, response.Error.Info)}
	}
	if response.Parse.Text == "" {
		return nil, &domain.ParseError{Kind: domain.RemoteResponse, Err: errors.New("THBWiki parse response has no parse.text")}
	}
	return thbWiki.ParseAlbumHTML(ctx, response.Parse.Text, options)
}

func (thbWiki *Source) apiEndpoint() *url.URL {
	return thbWiki.base.ResolveReference(&url.URL{Path: "/api.php"})
}

func (thbWiki *Source) ParseAlbumHTML(
	ctx context.Context,
	htmlContent string,
	options source.FetchOptions,
) ([]domain.Metadata, error) {
	cover := options.Cover
	document, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return nil, &domain.ParseError{Kind: domain.RemoteResponse, Err: fmt.Errorf("parse THBWiki album HTML: %w", err)}
	}
	infoTable := document.Find(".doujininfo").First()
	if infoTable.Length() == 0 {
		return nil, source.ErrNotAlbum
	}
	album := tableValue(infoTable, "名称")
	albumOrder := tableValue(infoTable, "编号")
	albumArtists := tableLinks(infoTable, "制作方")
	for index, artist := range albumArtists {
		if replacement, exists := albumArtistAlternateNames[artist]; exists {
			albumArtists[index] = replacement
		}
	}
	genreValue := tableValue(infoTable, "风格类型")
	genres := []string{}
	if genreValue != "" {
		genres = splitValues(genreValue)
	}
	year := leadingDigits(tableValue(infoTable, "首发日期"))
	if len(cover) == 0 {
		image := document.Find(".cover-artwork img").First()
		if image.Length() > 0 {
			sourceURL, exists := image.Attr("src")
			if exists && sourceURL != "" {
				cover, err = thbWiki.downloadCover(ctx, sourceURL)
				if err != nil {
					return nil, err
				}
			}
		}
	}
	metadata := make([]domain.Metadata, 0)
	var parseErr error
	discNumber := 0
	document.Find(".musicTable").EachWithBreak(func(_ int, table *goquery.Selection) bool {
		discNumber++
		table.Find("tr").EachWithBreak(func(_ int, row *goquery.Selection) bool {
			if findTrackNumberCell(row).Length() == 0 {
				return true
			}
			item, err := thbWiki.parseTrack(ctx, row, options.Lyric)
			if err != nil {
				parseErr = err
				return false
			}
			item.DiscNumber = fmt.Sprint(discNumber)
			item.Album = album
			item.AlbumOrder = albumOrder
			item.AlbumArtists = append([]string(nil), albumArtists...)
			item.Genres = append([]string{}, genres...)
			item.Year = year
			item.CoverImage = cover
			metadata = append(metadata, item)
			return true
		})
		return parseErr == nil
	})
	if parseErr != nil {
		return nil, parseErr
	}
	return metadata, nil
}

func (thbWiki *Source) downloadCover(ctx context.Context, sourceURL string) ([]byte, error) {
	parsed, err := thbWiki.base.Parse(sourceURL)
	if err != nil {
		return nil, fmt.Errorf("resolve THBWiki cover URL: %w", err)
	}
	parsed.Path = strings.Replace(parsed.Path, "/thumb/", "/", 1)
	parsed.Path = path.Dir(parsed.Path)
	data, err := thbWiki.get(ctx, parsed.String())
	if err != nil {
		return nil, fmt.Errorf("download THBWiki cover: %w", err)
	}
	return data, nil
}

func (thbWiki *Source) get(ctx context.Context, endpoint string) ([]byte, error) {
	response, err := thbWiki.client.R().SetContext(ctx).Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("request %s: %w", endpoint, err)
	}
	return response.Body(), nil
}

func tableValue(table *goquery.Selection, label string) string {
	value := ""
	table.Find(".label").EachWithBreak(func(_ int, selection *goquery.Selection) bool {
		if strings.TrimSpace(selection.Text()) != label {
			return true
		}
		value = strings.TrimSpace(selection.Next().Text())
		return false
	})
	return value
}

func tableLinks(table *goquery.Selection, label string) []string {
	var values []string
	table.Find(".label").EachWithBreak(func(_ int, selection *goquery.Selection) bool {
		if strings.TrimSpace(selection.Text()) != label {
			return true
		}
		selection.Next().Find("a").Each(func(_ int, link *goquery.Selection) {
			value := strings.TrimSpace(link.Text())
			if value != "" {
				values = append(values, value)
			}
		})
		return false
	})
	return values
}

func leadingDigits(value string) string {
	end := 0
	for end < len(value) && value[end] >= '0' && value[end] <= '9' {
		end++
	}
	return value[:end]
}
