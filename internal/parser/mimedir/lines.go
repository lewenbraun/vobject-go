package mimedir

import (
	"bufio"
	"io"
	"strings"

	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	lineTerminators  = "\r\n"
	foldedLineJoin   = "\n "
	falsyLine        = "0"
	continuationTab  = '\t'
	continuationMark = ' '
)

type lineReader struct {
	source    *bufio.Reader
	buffered  *string
	lineIndex int
	startLine int
	rawLine   string
}

func newLineReader(input io.Reader) *lineReader {
	return &lineReader{source: bufio.NewReader(input)}
}

func (r *lineReader) physicalLine() (string, bool) {
	data, err := r.source.ReadString('\n')
	if data == "" && err != nil {
		return "", false
	}

	return strings.TrimRight(data, lineTerminators), true
}

func (r *lineReader) readLine() (string, error) {
	rawLine, err := r.nextRawLine()
	if err != nil {
		return "", err
	}

	r.startLine = r.lineIndex
	line := rawLine
	for {
		continuation, folded := r.lookAhead()
		if !folded {
			break
		}

		line += continuation
		rawLine += foldedLineJoin + continuation
	}

	r.rawLine = rawLine

	return line, nil
}

func (r *lineReader) nextRawLine() (string, error) {
	if r.buffered != nil {
		rawLine := *r.buffered
		r.buffered = nil

		return rawLine, nil
	}

	for {
		rawLine, ok := r.physicalLine()
		if !ok {
			return "", vobject.NewEndOfDocumentError()
		}

		if rawLine != "" {
			r.lineIndex++

			return rawLine, nil
		}
	}
}

func (r *lineReader) lookAhead() (string, bool) {
	nextLine, _ := r.physicalLine()
	r.lineIndex++
	if nextLine == "" || nextLine == falsyLine {
		return "", false
	}

	if nextLine[0] == continuationTab || nextLine[0] == continuationMark {
		return nextLine[1:], true
	}

	r.buffered = &nextLine

	return "", false
}

func (r *lineReader) hasBufferedLine() bool {
	return r.buffered != nil && *r.buffered != "" && *r.buffered != falsyLine
}
