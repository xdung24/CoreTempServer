package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type telegramSender struct {
	token  string
	chatID string
	client *http.Client
}

func newTelegramSender(token, chatID string) (*telegramSender, error) {
	if token == "" || chatID == "" {
		return nil, errors.New("direct Telegram delivery requires TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID")
	}
	return &telegramSender{
		token:  token,
		chatID: chatID,
		client: &http.Client{
			Timeout: 10 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

func (sender *telegramSender) Send(message string) error {
	form := url.Values{"chat_id": {sender.chatID}, "text": {message}}
	response, err := sender.client.PostForm(
		"https://api.telegram.org/bot"+sender.token+"/sendMessage", form,
	)
	if err != nil {
		// HTTP errors can include the request URL, which contains the bot token.
		return errors.New("Telegram request failed; check connectivity and bot settings")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Telegram returned HTTP %d", response.StatusCode)
	}
	var result struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return errors.New("invalid Telegram response")
	}
	if !result.OK {
		description := strings.ReplaceAll(result.Description, sender.token, "[redacted]")
		if description == "" {
			return errors.New("Telegram rejected the message")
		}
		return fmt.Errorf("Telegram rejected the message: %s", description)
	}
	return nil
}
