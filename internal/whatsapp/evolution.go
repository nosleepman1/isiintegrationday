package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// EvolutionClient talks to a private Evolution API v2 instance for WhatsApp OTP & ticket alerts.
type EvolutionClient struct {
	baseURL    string
	apiKey     string
	instance   string
	httpClient *http.Client
}

type StatusInfo struct {
	Configured bool   `json:"configured"`
	Instance   string `json:"instance"`
	State      string `json:"state"`
	Connected  bool   `json:"connected"`
}

type ConnectQR struct {
	Instance    string `json:"instance"`
	State       string `json:"state"`
	Connected   bool   `json:"connected"`
	QRBase64    string `json:"qrBase64,omitempty"`
	PairingCode string `json:"pairingCode,omitempty"`
}

func NewEvolutionClient(baseURL, apiKey, instance string) *EvolutionClient {
	return &EvolutionClient{
		baseURL:  strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		apiKey:   strings.TrimSpace(apiKey),
		instance: strings.TrimSpace(instance),
		httpClient: &http.Client{
			Timeout: 12 * time.Second,
		},
	}
}

func (c *EvolutionClient) IsConfigured() bool {
	return c != nil && c.baseURL != "" && c.apiKey != "" && c.instance != ""
}

func (c *EvolutionClient) InstanceName() string {
	if c == nil {
		return ""
	}
	return c.instance
}

// SendText delivers a WhatsApp message to a normalized digits-only phone number (e.g. 221771234567).
func (c *EvolutionClient) SendText(ctx context.Context, digitsPhone, text string) error {
	if !c.IsConfigured() {
		return fmt.Errorf("passerelle WhatsApp non configurée")
	}

	endpoint := fmt.Sprintf("%s/message/sendText/%s", c.baseURL, url.PathEscape(c.instance))
	payload, err := json.Marshal(map[string]any{
		"number": digitsPhone,
		"text":   text,
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("evolution sendText request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("evolution sendText HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

// ConnectionState returns the live WhatsApp Web connection state ("open", "close", "connecting").
func (c *EvolutionClient) ConnectionState(ctx context.Context) (*StatusInfo, error) {
	if !c.IsConfigured() {
		return &StatusInfo{Configured: false, Instance: c.InstanceName(), State: "unconfigured"}, nil
	}

	endpoint := fmt.Sprintf("%s/instance/connectionState/%s", c.baseURL, url.PathEscape(c.instance))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("apikey", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return &StatusInfo{Configured: true, Instance: c.instance, State: "unreachable", Connected: false}, nil
	}
	defer resp.Body.Close()

	var parsed struct {
		Instance struct {
			State string `json:"state"`
		} `json:"instance"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8192)).Decode(&parsed); err != nil {
		return &StatusInfo{Configured: true, Instance: c.instance, State: "unknown", Connected: false}, nil
	}
	state := strings.ToLower(strings.TrimSpace(parsed.Instance.State))
	if state == "" {
		state = "closed"
	}
	return &StatusInfo{
		Configured: true,
		Instance:   c.instance,
		State:      state,
		Connected:  state == "open",
	}, nil
}

// FetchConnectQR asks Evolution API for a fresh pairing QR image (base64 data URI) if disconnected.
func (c *EvolutionClient) FetchConnectQR(ctx context.Context) (*ConnectQR, error) {
	if !c.IsConfigured() {
		return nil, fmt.Errorf("passerelle WhatsApp non configurée")
	}

	endpoint := fmt.Sprintf("%s/instance/connect/%s", c.baseURL, url.PathEscape(c.instance))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("apikey", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("evolution connect failed: %w", err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("evolution connect HTTP %d", resp.StatusCode)
	}

	var parsed struct {
		Base64      string `json:"base64"`
		PairingCode string `json:"pairingCode"`
		Instance    struct {
			State string `json:"state"`
		} `json:"instance"`
	}
	_ = json.Unmarshal(raw, &parsed)

	state := strings.ToLower(strings.TrimSpace(parsed.Instance.State))
	if state == "open" {
		return &ConnectQR{
			Instance:  c.instance,
			State:     "open",
			Connected: true,
		}, nil
	}
	return &ConnectQR{
		Instance:    c.instance,
		State:       "connecting",
		Connected:   false,
		QRBase64:    parsed.Base64,
		PairingCode: parsed.PairingCode,
	}, nil
}
