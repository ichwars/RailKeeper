package application

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestSendSMTPCancelsWhileWaitingForGreeting(t *testing.T) {
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	if err := listener.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	host, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		result <- sendSMTP(ctx, SMTPPasswordResetMailConfig{Host: host, Port: port, TLSMode: "none"},
			"recipient@example.test", []byte("synthetic message"))
	}()
	connection, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = connection.Close() }()
	cancel()
	select {
	case err := <-result:
		if err == nil {
			t.Fatal("SMTP reported delivery without receiving a greeting")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("SMTP continued waiting for a greeting after cancellation")
	}
}
