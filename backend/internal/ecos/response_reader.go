package ecos

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net"
)

const (
	DefaultResponseLineBytes = 16 * 1024
	DefaultResponseBytes     = 4 * 1024 * 1024
	DefaultResponseLines     = 16 * 1024
	MaxLiveBlockBytes        = 256 * 1024
	MaxLiveBlockLines        = 1024
)

var ErrResponseLimit = errors.New("ECoS-Protokollgrenze überschritten")

// ResponseLimits counts raw bytes, including line endings, and all lines, including empty ones.
type ResponseLimits struct {
	LineBytes int
	Bytes     int
	Lines     int
}

type ResponseReader struct {
	conn     net.Conn
	reader   *bufio.Reader
	limits   ResponseLimits
	bytes    int
	lines    int
	partial  []byte
	limitErr error
}

// NewResponseReader uses the normal reply limits for zero fields.
func NewResponseReader(conn net.Conn, reader *bufio.Reader, limits ResponseLimits) *ResponseReader {
	if limits.LineBytes <= 0 {
		limits.LineBytes = DefaultResponseLineBytes
	}
	if limits.Bytes <= 0 {
		limits.Bytes = DefaultResponseBytes
	}
	if limits.Lines <= 0 {
		limits.Lines = DefaultResponseLines
	}
	return &ResponseReader{conn: conn, reader: reader, limits: limits}
}

// ReadLine returns a trimmed, complete line. An idle deadline can interrupt a partial line;
// the next call resumes it with the same byte budget.
func (r *ResponseReader) ReadLine() (string, error) {
	if r.limitErr != nil {
		return "", r.limitErr
	}
	if r.lines >= r.limits.Lines {
		return "", r.exceed("Zeilenzahl")
	}
	if r.bytes >= r.limits.Bytes {
		return "", r.exceed("Gesamtgröße")
	}
	for {
		part, err := r.reader.ReadSlice('\n')
		r.bytes += len(part)
		lineBytes := len(r.partial) + len(part)
		if lineBytes > r.limits.LineBytes || (err != nil && lineBytes == r.limits.LineBytes) {
			return "", r.exceed("Zeilenlänge")
		}
		if r.bytes > r.limits.Bytes || (err != nil && r.bytes == r.limits.Bytes) {
			return "", r.exceed("Gesamtgröße")
		}
		if len(r.partial) > 0 || err != nil {
			r.partial = append(r.partial, part...)
			part = r.partial
		}
		if err == nil {
			line := string(bytes.TrimSpace(part))
			r.partial = r.partial[:0]
			r.lines++
			return line, nil
		}
		if !errors.Is(err, bufio.ErrBufferFull) {
			return "", err
		}
	}
}

// ResetBlock starts a fresh budget after the caller has accepted a complete protocol block.
func (r *ResponseReader) ResetBlock() {
	r.bytes = 0
	r.lines = 0
}

func (r *ResponseReader) exceed(limit string) error {
	r.limitErr = fmt.Errorf("%w: %s", ErrResponseLimit, limit)
	r.partial = nil
	_ = r.conn.Close()
	return r.limitErr
}
