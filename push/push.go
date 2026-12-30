// Package push sends notifications to browsers with Web Push.
package push

import (
	"context"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/SherClockHolmes/webpush-go"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
)

// ErrGone means that the browser no longer wants notifications.
var ErrGone = errors.New("the push subscription is gone")

// services are the push services of the browsers. Subscriptions come from users, so without
// this list anyone could make the server send requests to addresses in its own network.
var services = []string{"fcm.googleapis.com", ".push.apple.com", ".push.services.mozilla.com", ".notify.windows.com"}

type Message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	// Path is the page that opens when the notification is tapped.
	Path string `json:"path"`
}

type Subscription struct {
	Endpoint string
	P256dh   string
	Auth     string
}

// Valid reports whether the subscription has usable keys and belongs to a known push service.
func (s Subscription) Valid() bool {
	link, err := url.Parse(s.Endpoint)
	if err != nil || link.Scheme != "https" || link.Port() != "" || link.User != nil {
		return false
	}
	known := slices.ContainsFunc(services, func(service string) bool {
		return link.Host == service || (service[0] == '.' && strings.HasSuffix(link.Host, service))
	})
	point, err := base64.RawURLEncoding.DecodeString(s.P256dh)
	if err != nil {
		return false
	}
	if _, err := ecdh.P256().NewPublicKey(point); err != nil {
		return false
	}
	secret, err := base64.RawURLEncoding.DecodeString(s.Auth)

	return known && err == nil && len(secret) == 16
}

// PublicKey is what browsers need to subscribe.
func PublicKey(ctx context.Context) (string, error) {
	key, err := privateKey(ctx)
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()), nil
}

// privateKey comes from APP_KEY, so there is no second key to set up and keep.
func privateKey(ctx context.Context) (*ecdh.PrivateKey, error) {
	seed, err := hkdf.Key(sha256.New, []byte(config.From(ctx).App.Key), nil, "web push", 32)
	if err != nil {
		return nil, err
	}

	return ecdh.P256().NewPrivateKey(seed)
}

func Send(ctx context.Context, to Subscription, message Message) error {
	if !to.Valid() {
		return ErrGone
	}
	key, err := privateKey(ctx)
	if err != nil {
		return err
	}
	content, err := json.Marshal(message)
	if err != nil {
		return err
	}

	response, err := webpush.SendNotificationWithContext(ctx, content,
		&webpush.Subscription{Endpoint: to.Endpoint, Keys: webpush.Keys{P256dh: to.P256dh, Auth: to.Auth}},
		&webpush.Options{
			HTTPClient:      client{},
			Subscriber:      config.From(ctx).App.URL,
			TTL:             int((3 * 24 * time.Hour).Seconds()),
			VAPIDPublicKey:  base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()),
			VAPIDPrivateKey: base64.RawURLEncoding.EncodeToString(key.Bytes()),
		})
	if err != nil {
		return err
	}
	defer response.Body.Close()

	switch {
	case response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusGone:
		return ErrGone
	case response.StatusCode >= 300:
		reason, _ := io.ReadAll(io.LimitReader(response.Body, 500))

		return fmt.Errorf("the push service answered %d: %s", response.StatusCode, reason)
	}

	return nil
}

// client sends the library's requests with Laravel's HTTP client, which tests can fake.
type client struct{}

func (client) Do(request *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(request.Body)
	if err != nil {
		return nil, err
	}
	sender := httpclient.Timeout(10*time.Second).RedactURL().
		CheckRedirect(func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }).
		Body(body, request.Header.Get("Content-Type"))
	for name := range request.Header {
		if name != "Content-Type" {
			sender = sender.Header(name, request.Header.Get(name))
		}
	}

	return sender.Stream(request.Context(), request.Method, request.URL.String())
}
