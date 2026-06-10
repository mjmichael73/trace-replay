package importer

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

// HAR imports HTTP Archive format files.
type HAR struct{}

// NewHAR creates a HAR importer.
func NewHAR() *HAR {
	return &HAR{}
}

// Name returns the importer identifier.
func (h *HAR) Name() string {
	return "har"
}

// harDocument represents the top-level HAR structure.
type harDocument struct {
	Log harLog `json:"log"`
}

type harLog struct {
	Entries []harEntry `json:"entries"`
}

type harEntry struct {
	StartedDateTime string    `json:"startedDateTime"`
	Request         harRequest `json:"request"`
	Response        harResponse `json:"response"`
}

type harRequest struct {
	Method      string        `json:"method"`
	URL         string        `json:"url"`
	Headers     []harHeader   `json:"headers"`
	PostData    *harPostData  `json:"postData"`
	QueryString []harQuery    `json:"queryString"`
}

type harResponse struct {
	Status  int         `json:"status"`
	Headers []harHeader `json:"headers"`
	Content harContent  `json:"content"`
}

type harHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type harPostData struct {
	MimeType string `json:"mimeType"`
	Text     string `json:"text"`
}

type harQuery struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type harContent struct {
	MimeType string `json:"mimeType"`
	Text     string `json:"text"`
}

// Import parses HAR and streams canonical interactions.
// HAR requires full parse before streaming entries; entries are then emitted one at a time.
func (h *HAR) Import(ctx context.Context, reader io.Reader) (<-chan interaction.Interaction, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("read har: %w", err)
	}

	var doc harDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse har: %w", err)
	}

	ch := make(chan interaction.Interaction)
	go func() {
		defer close(ch)
		for idx, entry := range doc.Log.Entries {
			if ctx.Err() != nil {
				return
			}
			interactions := h.convertEntry(entry, idx)
			for _, i := range interactions {
				select {
				case ch <- i:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return ch, nil
}

func (h *HAR) convertEntry(entry harEntry, idx int) []interaction.Interaction {
	ts, err := time.Parse(time.RFC3339, entry.StartedDateTime)
	if err != nil {
		ts = time.Now()
	}

	reqHeaders := headersToMap(entry.Request.Headers)
	reqBody := []byte{}
	if entry.Request.PostData != nil {
		reqBody = []byte(entry.Request.PostData.Text)
	}

	respHeaders := headersToMap(entry.Response.Headers)
	respBody := []byte(entry.Response.Content.Text)

	parsedURL, _ := url.Parse(entry.Request.URL)
	service := parsedURL.Host
	operation := entry.Request.Method + " " + pathOf(parsedURL)

	reqPayload := interaction.Payload{
		Headers: reqHeaders,
		Body:    reqBody,
		Attributes: map[string]string{
			"url":    entry.Request.URL,
			"method": entry.Request.Method,
		},
	}

	respPayload := &interaction.Payload{
		Headers: respHeaders,
		Body:    respBody,
		Attributes: map[string]string{
			"status": fmt.Sprintf("%d", entry.Response.Status),
		},
	}

	if isGraphQL(entry) {
		gql := h.toGraphQLInteraction(idx, ts, service, entry, reqPayload, respPayload)
		return []interaction.Interaction{gql}
	}

	return []interaction.Interaction{{
		ID:        fmt.Sprintf("har-%d", idx),
		Timestamp: ts,
		Protocol:  interaction.ProtocolHTTP,
		Service:   service,
		Operation: operation,
		Request:   reqPayload,
		Response:  respPayload,
		Metadata: map[string]string{
			"source": "har",
		},
	}}
}

func (h *HAR) toGraphQLInteraction(
	idx int,
	ts time.Time,
	service string,
	entry harEntry,
	req interaction.Payload,
	resp *interaction.Payload,
) interaction.Interaction {
	operation := "graphql"
	if entry.Request.PostData != nil {
		var body map[string]interface{}
		if err := json.Unmarshal([]byte(entry.Request.PostData.Text), &body); err == nil {
			if op, ok := body["operationName"].(string); ok && op != "" {
				operation = op
			}
		}
	}

	req.Attributes["graphql"] = "true"
	return interaction.Interaction{
		ID:        fmt.Sprintf("har-gql-%d", idx),
		Timestamp: ts,
		Protocol:  interaction.ProtocolGraphQL,
		Service:   service,
		Operation: operation,
		Request:   req,
		Response:  resp,
		Metadata: map[string]string{
			"source": "har",
		},
	}
}

func isGraphQL(entry harEntry) bool {
	if entry.Request.PostData == nil {
		return false
	}
	mime := entry.Request.PostData.MimeType
	if strings.Contains(mime, "application/graphql") {
		return true
	}
	if strings.Contains(mime, "application/json") {
		text := entry.Request.PostData.Text
		return strings.Contains(text, "query") || strings.Contains(text, "mutation")
	}
	url := entry.Request.URL
	return strings.Contains(url, "/graphql")
}

func headersToMap(headers []harHeader) map[string]string {
	m := make(map[string]string, len(headers))
	for _, h := range headers {
		m[h.Name] = h.Value
	}
	return m
}

func pathOf(u *url.URL) string {
	if u == nil {
		return "/"
	}
	if u.Path == "" {
		return "/"
	}
	return u.Path
}
