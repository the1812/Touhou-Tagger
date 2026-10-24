// Copyright 2016 Albert Nigmatzianov. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package id3v2

import (
	"bytes"
	"errors"
	"fmt"
	"io"
)

const frameHeaderSize = 10

var ErrUnsupportedVersion = errors.New("unsupported version of ID3 tag")
var errBlankFrame = errors.New("frame header contains only padding")

// ErrBodyOverflow is returned when a frame has greater size than the remaining tag size
var ErrBodyOverflow = errors.New("frame went over tag area")

type frameHeader struct {
	ID       string
	BodySize int64
}

// parse finds ID3v2 tag in rd and parses it to tag considering opts.
// If rd is smaller than expected, it returns ErrSmallHeaderSize.
func (tag *Tag) parse(rd io.Reader, opts Options) error {
	if rd == nil {
		return errors.New("rd is nil")
	}

	header, err := parseHeader(rd)
	if err == errNoTag || err == io.EOF {
		tag.init(rd, 0, 4)
		return nil
	}
	if err != nil {
		return fmt.Errorf("error by parsing tag header: %v", err)
	}
	if header.Version < 3 {
		return ErrUnsupportedVersion
	}

	tag.init(rd, tagHeaderSize+header.FramesSize, header.Version)
	if !opts.Parse {
		return nil
	}
	return tag.parseFrames(opts)
}

func (tag *Tag) init(rd io.Reader, originalSize int64, version byte) {
	tag.DeleteAllFrames()

	tag.reader = rd
	tag.originalSize = originalSize
	tag.version = version
	tag.setDefaultEncodingBasedOnVersion(version)
}

func (tag *Tag) parseFrames(opts Options) error {
	framesRd := &io.LimitedReader{R: tag.reader, N: tag.originalSize - tagHeaderSize}

	parseableIDs := tag.makeIDsFromDescriptions(opts.ParseFrames)
	isParseFramesProvided := len(opts.ParseFrames) > 0

	synchSafe := tag.Version() == 4

	br := getBufReader(nil)
	defer putBufReader(br)

	buf := getByteSlice(32 * 1024)
	defer putByteSlice(buf)

	for framesRd.N > 0 {
		header, err := parseFrameHeader(buf, framesRd, synchSafe)
		if err == errBlankFrame {
			for framesRd.N > 0 {
				padding := buf
				if framesRd.N < int64(len(padding)) {
					padding = padding[:framesRd.N]
				}
				if _, err := io.ReadFull(framesRd, padding); err != nil {
					return err
				}
				if bytes.Count(padding, []byte{0}) != len(padding) {
					return errors.New("non-zero data in tag padding")
				}
			}
			break
		}
		if err == io.EOF {
			return io.ErrUnexpectedEOF
		}
		if err != nil {
			return err
		}
		id, bodySize := header.ID, header.BodySize

		if bodySize > framesRd.N {
			return ErrBodyOverflow
		}

		bodyRd := getLimitedReader(framesRd, bodySize)
		defer putLimitedReader(bodyRd)

		if isParseFramesProvided && !parseableIDs[id] {
			if err := skipReaderBuf(bodyRd, buf); err != nil {
				return err
			}
			if bodyRd.N > 0 {
				return io.ErrUnexpectedEOF
			}
			continue
		}

		br.Reset(bodyRd)
		frame, err := parseFrameBody(id, br, tag.version)
		if err != nil && err != io.EOF {
			return err
		}
		if err := skipReaderBuf(br, buf); err != nil {
			return err
		}
		if bodyRd.N > 0 {
			return io.ErrUnexpectedEOF
		}

		tag.AddFrame(id, frame)

		if isParseFramesProvided && !mustFrameBeInSequence(id) {
			delete(parseableIDs, id)

			// If it was last ID in parseIDs, we don't need to parse
			// other frames, so end the parsing.
			if len(parseableIDs) == 0 {
				break
			}
		}
	}

	return nil
}

func (tag *Tag) makeIDsFromDescriptions(parseFrames []string) map[string]bool {
	ids := make(map[string]bool, len(parseFrames))

	for _, description := range parseFrames {
		ids[tag.CommonID(description)] = true
	}

	return ids
}

func parseFrameHeader(buf []byte, rd io.Reader, synchSafe bool) (frameHeader, error) {
	var header frameHeader

	if len(buf) < frameHeaderSize {
		return header, errors.New("parseFrameHeader: buf is smaller than frame header size")
	}

	fhBuf := buf[:frameHeaderSize]
	n, err := io.ReadFull(rd, fhBuf)
	if n > 0 && (err == nil || err == io.ErrUnexpectedEOF) && bytes.Count(fhBuf[:n], []byte{0}) == n {
		return header, errBlankFrame
	}
	if err != nil {
		return header, err
	}

	id := string(fhBuf[:4])
	for _, b := range fhBuf[:4] {
		if (b < 'A' || b > 'Z') && (b < '0' || b > '9') {
			return header, fmt.Errorf("invalid frame ID %q", id)
		}
	}
	bodySize, err := parseSize(fhBuf[4:8], synchSafe)
	if err != nil {
		return header, err
	}

	if bodySize == 0 {
		return header, fmt.Errorf("frame %q has an empty body", id)
	}

	header.ID = id
	header.BodySize = bodySize
	return header, nil
}

// skipReaderBuf just reads rd until io.EOF.
func skipReaderBuf(rd io.Reader, buf []byte) error {
	for {
		_, err := rd.Read(buf)
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func parseFrameBody(id string, br *bufReader, version byte) (Framer, error) {
	if id[0] == 'T' && id != "TXXX" {
		return parseTextFrame(br)
	}

	if parseFunc, exists := parsers[id]; exists {
		return parseFunc(br, version)
	}

	return parseUnknownFrame(br)
}
