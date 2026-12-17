package filesystem

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/the1812/Touhou-Tagger/go/internal/domain"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

func ScanAlbum(ctx context.Context, directory string) (domain.AlbumScan, error) {
	absolute, err := filepath.Abs(directory)
	if err != nil {
		return domain.AlbumScan{}, fmt.Errorf("resolve album directory: %w", err)
	}
	scan := domain.AlbumScan{Directory: absolute}
	collator := collate.New(language.English, collate.Numeric)
	directories := []string{absolute}
	for index := 0; index < len(directories); index++ {
		folder := directories[index]
		entries, err := os.ReadDir(folder)
		if err != nil {
			return domain.AlbumScan{}, fmt.Errorf("read audio directory %q: %w", folder, err)
		}
		slices.SortFunc(entries, func(a, b os.DirEntry) int {
			left, right := a.Name(), b.Name()
			leftNumber := left[0] >= '0' && left[0] <= '9'
			rightNumber := right[0] >= '0' && right[0] <= '9'
			if leftNumber != rightNumber {
				if leftNumber {
					return -1
				}
				return 1
			}
			return cmp.Or(collator.CompareString(left, right), strings.Compare(left, right))
		})
		for _, entry := range entries {
			if err := ctx.Err(); err != nil {
				return domain.AlbumScan{}, err
			}
			name := strings.ToLower(entry.Name())
			path := filepath.Join(folder, entry.Name())
			if entry.IsDir() {
				if index == 0 && strings.HasPrefix(name, "disc ") {
					directories = append(directories, path)
				}
				continue
			}
			if format, supported := audioFormat(name); supported {
				scan.AudioFiles = append(scan.AudioFiles, domain.AudioFile{Path: path, Format: format})
			}
			if index != 0 {
				continue
			}
			switch name {
			case "cover.jpg", "cover.jpeg", "cover.jpe", "cover.png":
				if scan.CoverPath == "" {
					scan.CoverPath = path
				}
			case "metadata.json", "metadata.jsonc":
				if scan.MetadataPath == "" {
					scan.MetadataPath = path
				}
			}
		}
	}
	return scan, nil
}

func audioFormat(name string) (domain.AudioFormat, bool) {
	switch filepath.Ext(name) {
	case ".mp3":
		return domain.FormatMP3, true
	case ".flac":
		return domain.FormatFLAC, true
	default:
		return "", false
	}
}
