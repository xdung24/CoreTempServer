package main

import (
	"context"
	"net"
	"strings"
	"testing"

	"coretemp-monitor/notify"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

func TestNormalizeNotifyAddress(t *testing.T) {
	tests := []struct {
		input   string
		want    string
		wantErr bool
	}{
		{input: "", want: ""},
		{input: "127.0.0.1:50061", want: "127.0.0.1:50061"},
		{input: "localhost:50061", want: "127.0.0.1:50061"},
		{input: "[::1]:50061", want: "[::1]:50061"},
		{input: "0.0.0.0:50061", wantErr: true},
		{input: "example.com:50061", wantErr: true},
		{input: "127.0.0.1:0", wantErr: true},
		{input: "127.0.0.1", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			got, err := normalizeNotifyAddress(test.input)
			if (err != nil) != test.wantErr {
				t.Fatalf("normalizeNotifyAddress() error = %v, wantErr %v", err, test.wantErr)
			}
			if got != test.want {
				t.Errorf("normalizeNotifyAddress() = %q, want %q", got, test.want)
			}
		})
	}
}

type testNotifyServer struct {
	notify.UnimplementedNotifierServer
	message chan string
}

func (server *testNotifyServer) SendMessage(_ context.Context, request *notify.NotifyRequest) (*notify.NotifyResponse, error) {
	server.message <- request.GetMessage()
	return &notify.NotifyResponse{Sent: false, Error: "Telegram is not configured"}, nil
}

func TestNotifyRelaySurfacesServerDeliveryFailure(t *testing.T) {
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	testServer := &testNotifyServer{message: make(chan string, 1)}
	notify.RegisterNotifierServer(server, testServer)
	go func() {
		_ = server.Serve(listener)
	}()
	defer server.Stop()

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return listener.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	relay := &notifyRelay{conn: conn, client: notify.NewNotifierClient(conn)}
	defer relay.Close()

	err = relay.Send("temperature threshold crossed")
	if err == nil || !strings.Contains(err.Error(), "Telegram is not configured") {
		t.Fatalf("Send() error = %v, want server delivery failure", err)
	}
	select {
	case message := <-testServer.message:
		if message != "temperature threshold crossed" {
			t.Errorf("server received message %q", message)
		}
	default:
		t.Fatal("notify server did not receive the message")
	}
}
