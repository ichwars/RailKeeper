package application

import (
	"context"
	"errors"
	"net"
	"testing"

	"railkeeper/backend/internal/digitaltarget"
)

func TestECoSDialPathsRejectAnUnapprovedStoredTarget(t *testing.T) {
	for _, test := range []struct {
		name string
		host string
		want error
	}{
		{"loopback", "127.0.0.1", digitaltarget.ErrUnsafeTarget},
		{"unapproved private address", "192.168.20.22", digitaltarget.ErrTargetNotAllowed},
	} {
		t.Run(test.name, func(t *testing.T) {
			assertECoSDialPathsRejectTarget(t, test.host, test.want)
		})
	}
}

func assertECoSDialPathsRejectTarget(t *testing.T, host string, want error) {
	t.Helper()
	service := NewECoSService(WithECoSTargets(testDigitalTargets(t, "ecos=192.168.20.21:15471")))
	service.client.DialContext = func(context.Context, string, string) (net.Conn, error) {
		t.Fatal("unsafe ECoS target reached the socket")
		return nil, nil
	}
	ctx := t.Context()
	// Stored settings created before target validation can still reach these
	// entry points, so rejection belongs at the socket boundary as well.
	input := ECoSConnectionInput{Host: host, Port: defaultECoSPort}
	result, err := service.TestConnection(ctx, input)
	if err != nil || result == nil || result.Connected {
		t.Fatalf("connection test accepted unsafe target: %+v, %v", result, err)
	}

	_, liveErr := service.StartLive(ctx, input)
	_, countErr := service.CountLocomotives(ctx, input)
	_, readErr := service.exchangeRequestedGet(ctx, input.Host, input.Port, 1002, "get(1002, name)")
	_, writeErr := service.exchangeControlledCommands(ctx, input.Host, input.Port, 1002, nil)
	_, controlErr := service.AcquireImageControl(ctx, input, 1002)
	for _, call := range []struct {
		name string
		err  error
	}{
		{"live", liveErr}, {"count", countErr}, {"requested read", readErr},
		{"controlled exchange", writeErr}, {"image control", controlErr},
	} {
		if !errors.Is(call.err, want) {
			t.Errorf("%s returned %v, want target rejection", call.name, call.err)
		}
	}
}
