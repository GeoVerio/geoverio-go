package geoverio

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type fixture func(*http.Request) (*http.Response, error)

func (f fixture) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestClient(t *testing.T) {
	t.Setenv("GEOVERIO_API_KEY", "demo")
	c, e := NewClient("", 0)
	if e != nil {
		t.Fatal(e)
	}
	status := 200
	var calls []string
	c.http.Transport = fixture(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "Bearer demo" {
			t.Fatal("auth")
		}
		calls = append(calls, r.URL.String())
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})
	ctx := context.Background()
	if _, e = c.IP(ctx, "8.8.8.8"); e != nil {
		t.Fatal(e)
	}
	if _, e = c.Autocomplete(ctx, "A & B"); e != nil {
		t.Fatal(e)
	}
	if _, e = c.Tax(ctx, "12345"); e != nil {
		t.Fatal(e)
	}
	if _, e = c.Paycheck(ctx, 2000, "TX"); e != nil {
		t.Fatal(e)
	}
	for i, want := range []string{"ip.geoverio.com/v1/ip/8.8.8.8", "autocomplete.geoverio.com/v1/autocomplete?q=A+%26+B", "tax.geoverio.com/v1/tax?address=12345", "payroll.geoverio.com/v1/paycheck/quick?frequency=biweekly&gross=2000&state=TX"} {
		if calls[i] != "https://"+want {
			t.Fatal(calls[i])
		}
	}
	status = 429
	_, e = c.IP(ctx, "8.8.8.8")
	var api *APIError
	if !errors.As(e, &api) || api.StatusCode != 429 {
		t.Fatal(e)
	}
	if _, e = c.IP(ctx, "bad"); e == nil {
		t.Fatal("accepted invalid IP")
	}
}
