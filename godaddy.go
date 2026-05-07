package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	apiKey    string
	apiSecret string
	baseURL   string
	http      *http.Client
}

func NewClient(apiKey, apiSecret, baseURL string) *Client {
	return &Client{
		apiKey:    apiKey,
		apiSecret: apiSecret,
		baseURL:   baseURL,
		http:      &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) doRequest(method, path string, body any) ([]byte, error) {
	url := c.baseURL + path
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("sso-key %s:%s", c.apiKey, c.apiSecret))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		var apiErr APIError
		if json.Unmarshal(respBody, &apiErr) == nil && apiErr.Message != "" {
			msg := fmt.Sprintf("API error %d: %s - %s", resp.StatusCode, apiErr.Code, apiErr.Message)
			for _, f := range apiErr.Fields {
				msg += fmt.Sprintf("\n  %s: %s", f.Path, f.Message)
			}
			return nil, fmt.Errorf(msg)
		}
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
	}
	return respBody, nil
}

func (c *Client) GetDomains() ([]Domain, error) {
	body, err := c.doRequest("GET", "/v1/domains", nil)
	if err != nil {
		return nil, err
	}
	var domains []Domain
	if err := json.Unmarshal(body, &domains); err != nil {
		return nil, fmt.Errorf("decode domains: %w", err)
	}
	return domains, nil
}

func (c *Client) GetCNAMERecords(domain string) ([]DNSRecord, error) {
	path := fmt.Sprintf("/v1/domains/%s/records/CNAME", domain)
	body, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var records []DNSRecord
	if err := json.Unmarshal(body, &records); err != nil {
		return nil, fmt.Errorf("decode records: %w", err)
	}
	return records, nil
}

func (c *Client) AddCNAMERecord(domain string, record DNSRecord) error {
	path := fmt.Sprintf("/v1/domains/%s/records", domain)
	_, err := c.doRequest("PATCH", path, []DNSRecord{record})
	return err
}

func (c *Client) ReplaceCNAMERecords(domain string, records []DNSRecord) error {
	path := fmt.Sprintf("/v1/domains/%s/records/CNAME", domain)
	_, err := c.doRequest("PUT", path, records)
	return err
}

func (c *Client) DeleteCNAMERecord(domain, name string) error {
	records, err := c.GetCNAMERecords(domain)
	if err != nil {
		return fmt.Errorf("fetch records: %w", err)
	}
	filtered := make([]DNSRecord, 0, len(records))
	for _, r := range records {
		if r.Name != name {
			filtered = append(filtered, r)
		}
	}
	return c.ReplaceCNAMERecords(domain, filtered)
}
