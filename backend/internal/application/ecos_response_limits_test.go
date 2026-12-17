package application

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	ecospkg "railkeeper/backend/internal/ecos"
)

func TestECoSLiveStopsAtBlockLimits(t *testing.T) {
	for _, test := range []struct {
		name, data string
	}{
		{"line count", strings.Repeat("  \r\n", ecospkg.MaxLiveBlockLines)},
		{"total bytes", strings.Repeat(strings.Repeat("x", 1023)+"\n", ecospkg.MaxLiveBlockBytes/1024)},
	} {
		t.Run(test.name, func(t *testing.T) {
			service := NewECoSService()
			service.liveStatus = ECoSLiveStatus{State: ECoSLiveRunning, Connected: true}
			conn, peer := net.Pipe()
			defer func() { _ = peer.Close() }()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			done := make(chan struct{})
			go service.runECoSLiveSession(ctx, cancel, 0, nil, conn, bufio.NewReader(conn), service.client, nil, done)
			if err := peer.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
				t.Fatal(err)
			}
			valid := "<EVENT 1>\r\n1 status[GO]\r\n<END 0 (OK)>\r\n"
			if _, err := io.WriteString(peer, valid+valid+"<EVENT 1>\r\n"+test.data); err != nil && !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Fatal("live session did not finish")
			}
			status := service.LiveStatus()
			if status.Connected || status.State != ECoSLiveInterrupted || status.BlocksReceived != 2 ||
				status.Diagnosis.LastError != "ECoS-Protokollgrenze überschritten." {
				t.Fatalf("live status after reaching budget: %#v", status)
			}
			var probe [1]byte
			if _, err := peer.Read(probe[:]); !errors.Is(err, io.EOF) {
				t.Fatalf("live connection still open: %v", err)
			}
		})
	}
}

func TestECoSRequestedGetIncludesSkippedLinesInResponseBudget(t *testing.T) {
	listener := startECoSTestServer(t, func(command string) []string {
		if strings.HasPrefix(command, "request(") {
			// A full budget of empty lines is still counted before the detail reply.
			return make([]string, ecospkg.DefaultResponseLines)
		}
		return []string{"<REPLY " + command + ">", "<END 0 (OK)>"}
	})
	defer func() { _ = listener.Close() }()
	host, port := splitTestAddress(t, listener.Addr().String())
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	lines, err := NewECoSService().exchangeRequestedGet(ctx, host, port, 1001, "get(1001, name)")
	if len(lines) != 0 || !errors.Is(err, ecospkg.ErrResponseLimit) {
		t.Fatalf("oversized prelude = %q, %v", lines, err)
	}
}
