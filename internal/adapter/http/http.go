package httpadapter

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/traffic-dev/trace-replay/internal/adapter"
	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

// Adapter replays HTTP interactions.
type Adapter struct {
	client  *http.Client
	baseURL string
}

// Config holds HTTP adapter configuration.
type Config struct {
	BaseURL string
	Timeout time.Duration
}

// New creates an HTTP protocol adapter.
func New(cfg Config) *Adapter {
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	return &Adapter{
		client: &http.Client{Timeout: timeout},
		baseURL: strings.TrimRight(cfg.BaseURL, "/"),
	}
}

// Name returns the protocol identifier.
func (a *Adapter) Name() string {
	return interaction.ProtocolHTTP
}

// Replay executes an HTTP interaction against the target.
func (a *Adapter) Replay(ctx context.Context, i interaction.Interaction) (adapter.ReplayResult, error) {
	start := time.Now()
	result := adapter.ReplayResult{
		InteractionID: i.ID,
	}

	url := i.Request.Attributes["url"]
	if url == "" {
		url = a.baseURL + i.Operation
	}
	if a.baseURL != "" && !strings.HasPrefix(url, "http") {
		url = a.baseURL + url
	}

	method := i.Request.Attributes["method"]
	if method == "" {
		method = http.MethodGet
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(i.Request.Body))
	if err != nil {
		result.Error = err.Error()
		return result, err
	}

	for k, v := range i.Request.Headers {
		req.Header.Set(k, v)
	}

	resp, err := a.client.Do(req)
	if err != nil {
		result.Error = err.Error()
		result.Latency = time.Since(start)
		return result, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		result.Error = err.Error()
		result.Latency = time.Since(start)
		return result, err
	}

	result.Latency = time.Since(start)
	result.Success = resp.StatusCode >= 200 && resp.StatusCode < 400
	result.StatusCode = resp.StatusCode
	result.Response = &interaction.Payload{
		Headers: headerToMap(resp.Header),
		Body:    body,
		Attributes: map[string]string{
			"status": fmt.Sprintf("%d", resp.StatusCode),
		},
	}
	return result, nil
}

func headerToMap(h http.Header) map[string]string {
	m := make(map[string]string, len(h))
	for k, vals := range h {
		if len(vals) > 0 {
			m[k] = vals[0]
		}
	}
	return m
}
