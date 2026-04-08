package delphi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// request is the internal representation passed to do().
type request struct {
	method string
	path   string            // template, may contain "{name}" placeholders
	pathP  map[string]string // substitutions for {name}
	query  url.Values
	body   any // marshaled to JSON if non-nil
}

func (c *Client) do(ctx context.Context, r *request, out any) error {
	endpoint := r.method + " " + r.path
	fullURL, err := c.buildURL(r)
	if err != nil {
		return fmt.Errorf("delphi: build url: %w", err)
	}

	var bodyBytes []byte
	if r.body != nil {
		bodyBytes, err = json.Marshal(r.body)
		if err != nil {
			return fmt.Errorf("delphi: marshal body: %w", err)
		}
	}

	for attempt := 0; attempt < c.retryMax; attempt++ {
		if err := c.limiter.Wait(ctx); err != nil {
			return err
		}

		req, err := http.NewRequestWithContext(ctx, r.method, fullURL, bytes.NewReader(bodyBytes))
		if err != nil {
			return fmt.Errorf("delphi: new request: %w", err)
		}
		req.Header.Set("X-API-Key", c.apiKey)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", c.userAgent)
		if r.body != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, doErr := c.httpClient.Do(req)
		if doErr != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if attempt == c.retryMax-1 {
				return fmt.Errorf("delphi: %s: %w", endpoint, doErr)
			}
			if err := sleep(ctx, c.backoff(attempt)); err != nil {
				return err
			}
			continue
		}

		// Read body so we can decode either success or error.
		bodyBytesResp, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if out == nil || len(bodyBytesResp) == 0 {
				return nil
			}
			if err := json.Unmarshal(bodyBytesResp, out); err != nil {
				return fmt.Errorf("delphi: %s: decode: %w", endpoint, err)
			}
			return nil
		}

		apiErr := decodeAPIError(resp, bodyBytesResp, endpoint)

		if isRetryable(resp.StatusCode) && attempt < c.retryMax-1 {
			delay := c.backoff(attempt)
			if apiErr.RetryAfter > 0 {
				delay = apiErr.RetryAfter
			}
			if err := sleep(ctx, delay); err != nil {
				return err
			}
			continue
		}
		return apiErr
	}
	return errors.New("delphi: retries exhausted")
}

func (c *Client) buildURL(r *request) (string, error) {
	path := r.path
	for k, v := range r.pathP {
		path = strings.ReplaceAll(path, "{"+k+"}", url.PathEscape(v))
	}
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return "", err
	}
	if len(r.query) > 0 {
		u.RawQuery = r.query.Encode()
	}
	return u.String(), nil
}

func decodeAPIError(resp *http.Response, body []byte, endpoint string) *APIError {
	ae := &APIError{StatusCode: resp.StatusCode, Endpoint: endpoint}
	var parsed struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &parsed) == nil && parsed.Error != "" {
		ae.Message = parsed.Error
	} else {
		ae.Message = http.StatusText(resp.StatusCode)
	}
	if ra := resp.Header.Get("Retry-After"); ra != "" {
		if secs, err := strconv.Atoi(ra); err == nil {
			ae.RetryAfter = time.Duration(secs) * time.Second
		} else if t, err := http.ParseTime(ra); err == nil {
			d := time.Until(t)
			if d > 0 {
				ae.RetryAfter = d
			}
		}
	}
	return ae
}

func isRetryable(status int) bool {
	switch status {
	case 429, 502, 503, 504:
		return true
	}
	return false
}

func (c *Client) backoff(attempt int) time.Duration {
	base := float64(c.retryBase) * math.Pow(2, float64(attempt))
	jitter := (rand.Float64()*0.4 - 0.2) * base // ±20%
	return time.Duration(base + jitter)
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
