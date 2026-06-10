package graphqladapter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/traffic-dev/trace-replay/internal/adapter"
	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

// Adapter replays GraphQL interactions.
type Adapter struct {
	client  *http.Client
	baseURL string
}

// Config holds GraphQL adapter configuration.
type Config struct {
	BaseURL string
	Timeout time.Duration
}

// New creates a GraphQL protocol adapter.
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
	return interaction.ProtocolGraphQL
}

// Replay executes a GraphQL interaction against the target endpoint.
func (a *Adapter) Replay(ctx context.Context, i interaction.Interaction) (adapter.ReplayResult, error) {
	start := time.Now()
	result := adapter.ReplayResult{
		InteractionID: i.ID,
	}

	url := i.Request.Attributes["url"]
	if url == "" {
		url = a.baseURL
		if !strings.HasSuffix(url, "/graphql") {
			url = url + "/graphql"
		}
	}
	if a.baseURL != "" && !strings.HasPrefix(url, "http") {
		url = a.baseURL + url
	}

	body := i.Request.Body
	if len(body) == 0 {
		payload := map[string]interface{}{
			"query": i.Operation,
		}
		body, _ = json.Marshal(payload)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		result.Error = err.Error()
		return result, err
	}

	req.Header.Set("Content-Type", "application/json")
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

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		result.Error = err.Error()
		result.Latency = time.Since(start)
		return result, err
	}

	result.Latency = time.Since(start)
	result.StatusCode = resp.StatusCode
	result.Success = resp.StatusCode == http.StatusOK && !hasGraphQLErrors(respBody)
	result.Response = &interaction.Payload{
		Body: respBody,
		Attributes: map[string]string{
			"status": fmt.Sprintf("%d", resp.StatusCode),
		},
	}
	return result, nil
}

func hasGraphQLErrors(body []byte) bool {
	var parsed struct {
		Errors []json.RawMessage `json:"errors"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return false
	}
	return len(parsed.Errors) > 0
}
