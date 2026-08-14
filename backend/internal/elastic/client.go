package elastic

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	baseUrl *url.URL
	http    *http.Client
}

func NewClient(host string, auth Auth) (*Client, error) {
	baseUrl, err := url.Parse(host)
	if err != nil {
		return nil, fmt.Errorf("parse elasticsearch url: %w", err)
	}

	if baseUrl.Scheme != "http" && baseUrl.Scheme != "https" {
		return nil, fmt.Errorf("invalid elasticsearch url scheme: %s", baseUrl.Scheme)
	}

	if baseUrl.Host == "" {
		return nil, errors.New("host is required")
	}

	transport := &authTransport{
		base: http.DefaultTransport,
		auth: auth,
	}

	return &Client{
		baseUrl: baseUrl,
		http: &http.Client{
			Transport: transport,
			Timeout:   15 * time.Second,

			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

func (c *Client) Do(
	ctx context.Context,
	method string,
	path string,
	body io.Reader,
) (*http.Response, error) {
	u, err := url.Parse(path)
	if err != nil {
		return nil, err
	}

	target := c.baseUrl.ResolveReference(u)

	req, err := http.NewRequestWithContext(ctx, method, target.String(), body)

	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	return c.http.Do(req)
}

func (c *Client) Authenticate(ctx context.Context) error {
	result, err := c.Do(ctx, http.MethodGet, "/_security/_authenticate", nil)

	if err != nil {
		return err
	}

	defer result.Body.Close()

	switch result.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusUnauthorized:
		return errors.New("invalid credentials")
	default:
		return fmt.Errorf("elasticsearch returned status %d", result.StatusCode)
	}
}
