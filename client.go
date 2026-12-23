// Package geoverio provides a server-side client for GeoVerio services.
package geoverio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const Version = "0.1.0"

type Report map[string]any
type Client struct {
	key  string
	http *http.Client
}
type APIError struct{ StatusCode int }

func (e *APIError) Error() string { return fmt.Sprintf("GeoVerio HTTP %d", e.StatusCode) }

// NewClient uses GEOVERIO_API_KEY when key is empty. Zero timeout selects eight seconds.
func NewClient(key string, timeout time.Duration) (*Client, error) {
	if key == "" {
		key = os.Getenv("GEOVERIO_API_KEY")
	}
	key = strings.TrimSpace(key)
	if key == "" || strings.ContainsAny(key, "\r\n") {
		return nil, errors.New("invalid GeoVerio key")
	}
	if timeout == 0 {
		timeout = 8 * time.Second
	}
	if timeout < 0 {
		return nil, errors.New("invalid timeout")
	}
	return &Client{key, &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}
func (c *Client) request(ctx context.Context, endpoint string, params url.Values) (Report, error) {
	if len(params) > 0 {
		endpoint += "?" + params.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	r, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, &APIError{r.StatusCode}
	}
	var data Report
	err = json.NewDecoder(r.Body).Decode(&data)
	if err != nil || data == nil {
		return nil, errors.New("invalid GeoVerio response")
	}
	return data, nil
}
func (c *Client) IP(ctx context.Context, address string) (Report, error) {
	if net.ParseIP(address) == nil {
		return nil, fmt.Errorf("invalid IP")
	}
	return c.request(ctx, "https://ip.geoverio.com/v1/ip/"+url.PathEscape(address), nil)
}
func (c *Client) Autocomplete(ctx context.Context, q string) (Report, error) {
	return c.request(ctx, "https://autocomplete.geoverio.com/v1/autocomplete", url.Values{"q": {q}})
}
func (c *Client) Tax(ctx context.Context, address string) (Report, error) {
	return c.request(ctx, "https://tax.geoverio.com/v1/tax", url.Values{"address": {address}})
}
func (c *Client) Paycheck(ctx context.Context, gross float64, state string) (Report, error) {
	if gross <= 0 || math.IsNaN(gross) || math.IsInf(gross, 0) {
		return nil, errors.New("invalid gross")
	}
	return c.request(ctx, "https://payroll.geoverio.com/v1/paycheck/quick", url.Values{"gross": {strconv.FormatFloat(gross, 'f', -1, 64)}, "state": {state}, "frequency": {"biweekly"}})
}
