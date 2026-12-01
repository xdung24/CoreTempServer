package main

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"coretemp-monitor/notify"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	defaultNotifyAddress = "127.0.0.1:50061"
	notifySendTimeout    = 5 * time.Second
)

type notifyRelay struct {
	conn   *grpc.ClientConn
	client notify.NotifierClient
}

func normalizeNotifyAddress(address string) (string, error) {
	if address == "" {
		return "", nil
	}
	host, port, err := net.SplitHostPort(address)
	if err != nil || port == "" {
		return "", fmt.Errorf("invalid notify address %q: specify a loopback host and port", address)
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return "", fmt.Errorf("invalid notify address %q: port must be between 1 and 65535", address)
	}
	if strings.EqualFold(host, "localhost") {
		host = "127.0.0.1"
	} else if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return "", fmt.Errorf("invalid notify address %q: only loopback addresses are allowed", address)
	}
	return net.JoinHostPort(host, port), nil
}

func newNotifyRelay(address string) (*notifyRelay, error) {
	if address == "" {
		return nil, nil
	}
	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("create notify server connection: %w", err)
	}
	return &notifyRelay{
		conn:   conn,
		client: notify.NewNotifierClient(conn),
	}, nil
}

func (relay *notifyRelay) Send(message string) error {
	ctx, cancel := context.WithTimeout(context.Background(), notifySendTimeout)
	defer cancel()

	response, err := relay.client.SendMessage(ctx, &notify.NotifyRequest{Message: message})
	if err != nil {
		return fmt.Errorf("rdpwatcher notify request failed: %w", err)
	}
	if response == nil {
		return fmt.Errorf("rdpwatcher notify server returned an empty response")
	}
	if !response.GetSent() {
		if response.GetError() == "" {
			return fmt.Errorf("rdpwatcher notify server could not deliver the message")
		}
		return fmt.Errorf("rdpwatcher could not deliver the message: %s", response.GetError())
	}
	return nil
}

func (relay *notifyRelay) Close() error {
	if relay == nil || relay.conn == nil {
		return nil
	}
	return relay.conn.Close()
}
