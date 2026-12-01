package main

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type telegramTestTransport func(*http.Request) (*http.Response, error)

func (transport telegramTestTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func TestTelegramSenderRequiresCredentials(t *testing.T) {
	for _, credentials := range [][2]string{{"", ""}, {"token", ""}, {"", "chat"}} {
		if _, err := newTelegramSender(credentials[0], credentials[1]); err == nil {
			t.Fatal("expected missing credentials error")
		}
	}
}

func TestTelegramSenderDelivery(t *testing.T) {
	for _, test := range []struct {
		name   string
		status int
		body   string
		failed bool
	}{
		{"success", 200, `{"ok":true}`, false},
		{"rejected", 200, `{"ok":false,"description":"invalid chat"}`, true},
		{"http failure", 429, `{"ok":false}`, true},
		{"invalid response", 200, `not json`, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			sender, err := newTelegramSender("test-token", "123")
			if err != nil {
				t.Fatal(err)
			}
			sender.client.Transport = telegramTestTransport(func(request *http.Request) (*http.Response, error) {
				if request.URL.String() != "https://api.telegram.org/bottest-token/sendMessage" {
					t.Errorf("unexpected endpoint: %s", request.URL)
				}
				if request.Method != http.MethodPost {
					t.Errorf("method = %s, want POST", request.Method)
				}
				if err := request.ParseForm(); err != nil {
					t.Fatal(err)
				}
				if request.Form.Get("chat_id") != "123" || request.Form.Get("text") != "CPU alert" {
					t.Errorf("unexpected payload: %v", request.Form)
				}
				return &http.Response{
					StatusCode: test.status,
					Body:       io.NopCloser(strings.NewReader(test.body)),
					Header:     make(http.Header),
				}, nil
			})
			if err := sender.Send("CPU alert"); (err != nil) != test.failed {
				t.Errorf("Send error = %v, want failure %v", err, test.failed)
			}
		})
	}
}

func TestTelegramSenderDoesNotExposeTokenInTransportError(t *testing.T) {
	sender, err := newTelegramSender("secret-token", "123")
	if err != nil {
		t.Fatal(err)
	}
	sender.client.Transport = telegramTestTransport(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("connection failed")
	})
	err = sender.Send("CPU alert")
	if err == nil || strings.Contains(err.Error(), "secret-token") {
		t.Fatalf("expected sanitized transport failure, got %v", err)
	}
}
