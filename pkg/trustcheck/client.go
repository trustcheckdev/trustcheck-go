// Package trustcheck reads public service status, statistics, announcements
// and breach catalog metadata from TrustCheck.
package trustcheck

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const DefaultOrigin = "https://trustchecked.org"

// Client can be reused by concurrent callers.
type Client struct {
	origin     string
	httpClient *http.Client
}

// New creates a client with a ten-second timeout.
func New() *Client {
	return &Client{DefaultOrigin, &http.Client{Timeout: 10 * time.Second}}
}

// NewWithHTTP configures a custom API origin and HTTP transport.
func NewWithHTTP(origin string, client *http.Client) (*Client, error) {
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
		u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || client == nil {
		return nil, errors.New("expected an HTTP(S) origin without credentials and a non-nil client")
	}
	return &Client{u.Scheme + "://" + u.Host, client}, nil
}

type HTTPError struct{ StatusCode int }

func (e *HTTPError) Error() string { return fmt.Sprintf("TrustCheck HTTP %d", e.StatusCode) }

type Health struct {
	OK            bool   `json:"ok"`
	Service       string `json:"service"`
	Version       string `json:"version"`
	UptimeSeconds uint64 `json:"uptimeSeconds"`
}

type Stats struct {
	TotalBreaches       uint64 `json:"totalBreaches"`
	TotalRecordsRaw     uint64 `json:"totalRecordsRaw"`
	NewThisWeekBreaches uint64 `json:"newThisWeekBreaches"`
	NewThisWeekRecords  uint64 `json:"newThisWeekRecords"`
}

type Announcement struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Message   string `json:"message"`
	Tag       string `json:"tag"`
	CreatedAt string `json:"createdAt"`
}

type Breach struct {
	Name        string   `json:"name"`
	Domain      string   `json:"domain"`
	Date        string   `json:"date"`
	AddedDate   string   `json:"addedDate"`
	PwnCount    uint64   `json:"pwnCount"`
	Fields      []string `json:"fields"`
	Verified    bool     `json:"verified"`
	Description string   `json:"description"`
}

type Catalog struct {
	TotalCatalog uint64   `json:"totalCatalog"`
	Items        []Breach `json:"items"`
}

func (c *Client) get(ctx context.Context, path string, out any, keys ...string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.origin+"/api/"+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "TrustCheck-Go/0.1 (+https://github.com/trustcheckdev/trustcheck-go)")
	res, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return &HTTPError{res.StatusCode}
	}
	const maxSize = 8 << 20
	body, err := io.ReadAll(io.LimitReader(res.Body, maxSize+1))
	if err != nil {
		return err
	}
	if len(body) > maxSize {
		return errors.New("TrustCheck response too large")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return fmt.Errorf("decode TrustCheck: %w", err)
	}
	if ok, present := fields["ok"]; present && string(ok) != "true" {
		return errors.New("unsuccessful TrustCheck response")
	}
	for _, key := range keys {
		if data := fields[key]; len(data) == 0 || string(data) == "null" {
			return fmt.Errorf("missing TrustCheck field %s", key)
		}
	}
	return json.Unmarshal(body, out)
}

func (c *Client) Health(ctx context.Context) (Health, error) {
	var h Health
	err := c.get(ctx, "health", &h, "ok", "service", "version", "uptimeSeconds")
	return h, err
}

func (c *Client) Stats(ctx context.Context) (Stats, error) {
	var s Stats
	err := c.get(ctx, "stats", &s, "totalBreaches", "totalRecordsRaw", "newThisWeekBreaches", "newThisWeekRecords")
	return s, err
}

func (c *Client) Announcements(ctx context.Context) ([]Announcement, error) {
	var response struct {
		Items []Announcement `json:"items"`
	}
	if err := c.get(ctx, "announcements", &response, "items"); err != nil {
		return nil, err
	}
	for _, row := range response.Items {
		if row.ID == "" || row.Title == "" {
			return nil, errors.New("invalid announcement")
		}
	}
	return response.Items, nil
}

// Breaches filters by catalog name, domain or data class. Limit must be 10 to 120.
func (c *Client) Breaches(ctx context.Context, query string, limit int) (Catalog, error) {
	if limit < 10 || limit > 120 {
		return Catalog{}, errors.New("limit must be from 10 to 120")
	}
	params := url.Values{"q": {query}, "limit": {strconv.Itoa(limit)}}
	var result Catalog
	if err := c.get(ctx, "breaches?"+params.Encode(), &result, "totalCatalog", "items"); err != nil {
		return Catalog{}, err
	}
	for _, row := range result.Items {
		if row.Name == "" || row.Fields == nil {
			return Catalog{}, errors.New("invalid catalog entry")
		}
	}
	return result, nil
}
