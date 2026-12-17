package ecos

import (
	"bufio"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

func TestResponseReaderCountsRawBytesAndLines(t *testing.T) {
	for _, test := range []struct {
		name, input string
		limits      ResponseLimits
		lines       int
	}{
		{"raw bytes include whitespace and CRLF", "  \r\nab\r\n", ResponseLimits{Bytes: 7}, 1},
		{"line count includes blank lines", " \n\n", ResponseLimits{Lines: 2}, 2},
		{"line length includes the delimiter", "12345678\n", ResponseLimits{LineBytes: 8}, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			conn, peer := responseTestPipe(t)
			response := NewResponseReader(conn, bufio.NewReader(strings.NewReader(test.input)), test.limits)
			for range test.lines {
				if line, err := response.ReadLine(); line != "" || err != nil {
					t.Fatalf("blank line = %q, %v", line, err)
				}
			}
			if line, err := response.ReadLine(); line != "" || !errors.Is(err, ErrResponseLimit) {
				t.Fatalf("rejected line = %q, %v", line, err)
			}
			requireClosedResponsePipe(t, peer)
		})
	}
}

func TestReadReplyRejectsUnterminatedLineBeforeReadingPastItsLimit(t *testing.T) {
	conn, peer := responseTestPipe(t)
	input := io.MultiReader(
		strings.NewReader("<REPLY get(1, info)>\r\n"+strings.Repeat("x", DefaultResponseLineBytes)),
		failingReadFixture{t: t},
	)
	lines, err := ReadReply(conn, bufio.NewReaderSize(input, 16), time.Second)
	if len(lines) != 0 || !errors.Is(err, ErrResponseLimit) {
		t.Fatalf("oversized reply = %q, %v", lines, err)
	}
	requireClosedResponsePipe(t, peer)
}

func TestResponseReaderAcceptsExactLimitsAndKeepsBufferedNextBlock(t *testing.T) {
	conn, _ := responseTestPipe(t)
	rawLine := strings.Repeat("x", 30) + "\r\n"
	input := rawLine + rawLine
	response := NewResponseReader(conn, bufio.NewReaderSize(strings.NewReader(input), 16),
		ResponseLimits{LineBytes: len(rawLine), Bytes: len(rawLine), Lines: 1})
	for range 2 {
		line, err := response.ReadLine()
		if line != strings.TrimSpace(rawLine) || err != nil {
			t.Fatalf("line at the limit = %q, %v", line, err)
		}
		response.ResetBlock()
	}
}

func TestResponseReaderResumesPartialLineAfterReadTimeout(t *testing.T) {
	conn, _ := responseTestPipe(t)
	input := iotest.TimeoutReader(iotest.OneByteReader(strings.NewReader("abcd\n")))
	response := NewResponseReader(conn, bufio.NewReader(input), ResponseLimits{Bytes: 5})
	if line, err := response.ReadLine(); line != "" || !errors.Is(err, iotest.ErrTimeout) {
		t.Fatalf("interrupted line = %q, %v", line, err)
	}
	if line, err := response.ReadLine(); line != "abcd" || err != nil {
		t.Fatalf("resumed line = %q, %v", line, err)
	}
}

type failingReadFixture struct{ t *testing.T }

func (f failingReadFixture) Read([]byte) (int, error) {
	f.t.Fatal("the reader requested bytes past the line limit")
	return 0, io.EOF
}

func responseTestPipe(t *testing.T) (net.Conn, net.Conn) {
	t.Helper()
	conn, peer := net.Pipe()
	t.Cleanup(func() { _ = conn.Close(); _ = peer.Close() })
	if err := peer.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	return conn, peer
}

func requireClosedResponsePipe(t *testing.T, peer net.Conn) {
	t.Helper()
	var oneByte [1]byte
	if _, err := peer.Read(oneByte[:]); !errors.Is(err, io.EOF) {
		t.Fatalf("peer did not observe a closed connection: %v", err)
	}
}
