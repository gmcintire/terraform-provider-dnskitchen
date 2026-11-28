// Package client is a small Go client for the dns.kitchen API (https://dns.kitchen/api).
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// DefaultBaseURL is the production dns.kitchen API host.
const DefaultBaseURL = "https://dns.kitchen"

// Client calls the dns.kitchen API with one API key.
type Client struct {
	baseURL   string
	apiKey    string
	userAgent string
	http      *http.Client
}

// New returns a client for baseURL that authenticates with apiKey.
func New(baseURL, apiKey, userAgent string) *Client {
	return &Client{
		baseURL:   strings.TrimRight(baseURL, "/"),
		apiKey:    apiKey,
		userAgent: userAgent,
		http:      &http.Client{Timeout: 60 * time.Second},
	}
}

// APIError is a non-2xx response from the API.
type APIError struct {
	StatusCode int
	Method     string
	Path       string
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("dns.kitchen %s %s: HTTP %d: %s", e.Method, e.Path, e.StatusCode, e.Message)
}

// IsNotFound reports whether err is an HTTP 404 from the API.
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

// ZoneMissing reports whether err from a zone request means the zone does not
// exist. The API answers HTTP 403 for a zone the account does not have, including
// one deleted moments ago, so a 403 is confirmed against the account's zone list.
// A bad API key fails that list too, and is reported as not missing.
func (c *Client) ZoneMissing(ctx context.Context, zone string, err error) bool {
	if IsNotFound(err) {
		return true
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
		return false
	}
	names, listErr := c.ListZones(ctx)
	if listErr != nil {
		return false
	}
	for _, name := range names {
		if strings.EqualFold(name, zone) {
			return false
		}
	}
	return true
}

// Zone is the information the API returns for one zone.
type Zone struct {
	Name              string         `json:"zone"`
	Created           string         `json:"created"`
	Updated           string         `json:"updated"`
	RecordCount       int            `json:"record_count"`
	RecordCountByType map[string]int `json:"record_count_by_type"`
}

// Record is a resource record as the API lists it.
type Record struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	TTL   int    `json:"ttl"`
	Class string `json:"class"`
	Type  string `json:"type"`
	Data  string `json:"data"`
}

// RecordInput is the body for creating or changing a record. Name is a fully
// qualified name with a trailing dot.
type RecordInput struct {
	Name  string `json:"name"`
	TTL   int    `json:"ttl"`
	Class string `json:"class"`
	Type  string `json:"type"`
	Data  string `json:"data"`
}

type errorBody struct {
	Error string `json:"error"`
}

type recordIDBody struct {
	RecordID string `json:"record_id"`
}

// ListZones returns the names of all zones on the account, sorted.
func (c *Client) ListZones(ctx context.Context) ([]string, error) {
	var out struct {
		Zones map[string]json.RawMessage `json:"zones"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/zones", nil, &out); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(out.Zones))
	for name := range out.Zones {
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}

// CreateZone adds a zone with its default SOA and NS records.
func (c *Client) CreateZone(ctx context.Context, name string) error {
	return c.do(ctx, http.MethodPost, zonePath(name), nil, nil)
}

// GetZone returns information about one zone.
func (c *Client) GetZone(ctx context.Context, name string) (*Zone, error) {
	var z Zone
	if err := c.do(ctx, http.MethodGet, zonePath(name), nil, &z); err != nil {
		return nil, err
	}
	return &z, nil
}

// DeleteZone removes a zone and all its records.
func (c *Client) DeleteZone(ctx context.Context, name string) error {
	return c.do(ctx, http.MethodDelete, zonePath(name), nil, nil)
}

// ListRecords returns every record in a zone, including SOA and NS.
func (c *Client) ListRecords(ctx context.Context, zone string) ([]Record, error) {
	var out struct {
		Records []Record `json:"records"`
	}
	if err := c.do(ctx, http.MethodGet, zonePath(zone)+"/records", nil, &out); err != nil {
		return nil, err
	}
	return out.Records, nil
}

// CreateRecord adds a record and returns its ID.
func (c *Client) CreateRecord(ctx context.Context, zone string, in RecordInput) (string, error) {
	var out recordIDBody
	if err := c.do(ctx, http.MethodPost, zonePath(zone)+"/record", withClass(in), &out); err != nil {
		return "", err
	}
	return requireID(out, "create")
}

// UpdateRecord replaces a record's values and returns the ID from the response.
// The API docs say IDs change with the record data. The live API kept the same ID
// in testing on 2026-11-28, so callers must store whichever ID comes back.
func (c *Client) UpdateRecord(ctx context.Context, zone, id string, in RecordInput) (string, error) {
	var out recordIDBody
	if err := c.do(ctx, http.MethodPut, recordPath(zone, id), withClass(in), &out); err != nil {
		return "", err
	}
	return requireID(out, "update")
}

// DeleteRecord removes a record by ID.
func (c *Client) DeleteRecord(ctx context.Context, zone, id string) error {
	return c.do(ctx, http.MethodDelete, recordPath(zone, id), nil, nil)
}

// FindRecord returns the record with the given ID from a list.
func FindRecord(records []Record, id string) (Record, bool) {
	for _, r := range records {
		if r.ID == id {
			return r, true
		}
	}
	return Record{}, false
}

func zonePath(zone string) string {
	return "/api/zone/" + url.PathEscape(zone)
}

func recordPath(zone, id string) string {
	return zonePath(zone) + "/record/" + url.PathEscape(id)
}

func withClass(in RecordInput) RecordInput {
	if in.Class == "" {
		in.Class = "IN"
	}
	return in
}

func requireID(out recordIDBody, op string) (string, error) {
	if out.RecordID == "" {
		return "", fmt.Errorf("dns.kitchen record %s: response has no record_id", op)
	}
	return out.RecordID, nil
}

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encoding %s %s body: %w", method, path, err)
		}
		reqBody = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return fmt.Errorf("building %s %s: %w", method, path, err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("dns.kitchen %s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading dns.kitchen %s %s response: %w", method, path, err)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		var eb errorBody
		msg := strings.TrimSpace(string(raw))
		if json.Unmarshal(raw, &eb) == nil && eb.Error != "" {
			msg = eb.Error
		}
		return &APIError{StatusCode: resp.StatusCode, Method: method, Path: path, Message: msg}
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("decoding dns.kitchen %s %s response: %w", method, path, err)
	}
	return nil
}
