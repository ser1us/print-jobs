// Package homeassistant sends notifications through a Home Assistant webhook automation.
package homeassistant

import (
	"context"
	"time"

	"go.laravel.com/httpclient"
)

type Client struct {
	// webhook is a secret, because anyone who knows it can send notifications.
	webhook string
}

type Notification struct {
	Title   string `json:"title"`
	Message string `json:"message"`
	// URL opens when the notification is tapped. It may be empty.
	URL string `json:"url"`
}

func NewClient(webhook string) *Client {
	return &Client{webhook: webhook}
}

func (c *Client) Enabled() bool {
	return c.webhook != ""
}

func (c *Client) Notify(ctx context.Context, notification Notification) error {
	_, err := httpclient.Timeout(5*time.Second).RedactURL().EnsureSuccessful().JSON(notification).Post(ctx, c.webhook)

	return err
}
