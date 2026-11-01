package importer

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

// nginxTimeLayout matches the timestamp format used by nginx's default
// $time_local variable, e.g. "10/Oct/2000:13:55:36 -0700".
const nginxTimeLayout = "02/Jan/2006:15:04:05 -0700"

// Nginx imports nginx access logs in the "common" and "combined" formats.
//
// Body limitations: nginx access logs record only request metadata (method,
// URI, protocol, status, and — in the combined format — referer and
// user-agent). They do not contain request or response bodies. Imported
// interactions therefore have empty request and response bodies, and the
// response payload carries only the status code and body size. Callers that
// need bodies must capture them via a different source (e.g. HAR or a capture
// proxy).
type Nginx struct{}

// NewNginx creates an nginx access log importer.
func NewNginx() *Nginx {
	return &Nginx{}
}

// Name returns the importer identifier.
func (n *Nginx) Name() string {
	return "nginx"
}

// Import streams interactions from an nginx access log, one line at a time.
// Malformed or blank lines are skipped rather than aborting the stream.
func (n *Nginx) Import(ctx context.Context, reader io.Reader) (<-chan interaction.Interaction, error) {
	ch := make(chan interaction.Interaction)
	go func() {
		defer close(ch)
		scanner := bufio.NewScanner(reader)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		idx := 0
		for scanner.Scan() {
			if ctx.Err() != nil {
				return
			}
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			entry, ok := parseNginxLine(line)
			if !ok {
				continue
			}
			interaction := n.toInteraction(entry, idx)
			idx++
			select {
			case ch <- interaction:
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch, nil
}

// nginxEntry holds the fields parsed from a single access log line.
type nginxEntry struct {
	remoteAddr string
	timeLocal  string
	method     string
	uri        string
	httpVer    string
	status     int
	bodyBytes  int
	referer    string
	userAgent  string
}

func (n *Nginx) toInteraction(entry nginxEntry, idx int) interaction.Interaction {
	ts, err := time.Parse(nginxTimeLayout, entry.timeLocal)
	if err != nil {
		ts = time.Now()
	}

	parsedURL, _ := url.Parse(entry.uri)
	operation := entry.method + " " + pathOf(parsedURL)

	reqHeaders := map[string]string{}
	if entry.userAgent != "" && entry.userAgent != "-" {
		reqHeaders["User-Agent"] = entry.userAgent
	}
	if entry.referer != "" && entry.referer != "-" {
		reqHeaders["Referer"] = entry.referer
	}

	reqAttributes := map[string]string{
		"method": entry.method,
		"uri":    entry.uri,
	}
	if entry.httpVer != "" {
		reqAttributes["http_version"] = entry.httpVer
	}
	if entry.remoteAddr != "" {
		reqAttributes["remote_addr"] = entry.remoteAddr
	}

	req := interaction.Payload{
		Headers:    reqHeaders,
		Attributes: reqAttributes,
	}

	resp := &interaction.Payload{
		Attributes: map[string]string{
			"status":     strconv.Itoa(entry.status),
			"body_bytes": strconv.Itoa(entry.bodyBytes),
		},
	}

	return interaction.Interaction{
		ID:        fmt.Sprintf("nginx-%d", idx),
		Timestamp: ts,
		Protocol:  interaction.ProtocolHTTP,
		Service:   parsedURL.Host,
		Operation: operation,
		Request:   req,
		Response:  resp,
		Metadata: map[string]string{
			"source": "nginx",
		},
	}
}

// parseNginxLine parses a single nginx "common" or "combined" access log line.
//
// combined: $remote_addr - $remote_user [$time_local] "$request" $status
//           $body_bytes_sent "$http_referer" "$http_user_agent"
// common:   $remote_addr - $remote_user [$time_local] "$request" $status
//           $body_bytes_sent
func parseNginxLine(line string) (nginxEntry, bool) {
	var entry nginxEntry

	remoteAddr, rest, ok := splitField(line, ' ')
	if !ok {
		return entry, false
	}
	entry.remoteAddr = remoteAddr

	// Skip identity ("-") and remote user fields.
	_, rest, ok = splitField(rest, ' ')
	if !ok {
		return entry, false
	}
	_, rest, ok = splitField(rest, ' ')
	if !ok {
		return entry, false
	}

	timeLocal, rest, ok := extractDelimited(rest, '[', ']')
	if !ok {
		return entry, false
	}
	entry.timeLocal = timeLocal

	request, rest, ok := extractDelimited(rest, '"', '"')
	if !ok {
		return entry, false
	}
	method, uri, httpVer := parseRequestLine(request)
	if method == "" || uri == "" {
		return entry, false
	}
	entry.method = method
	entry.uri = uri
	entry.httpVer = httpVer

	rest = strings.TrimSpace(rest)
	statusStr, rest, ok := splitField(rest, ' ')
	if !ok {
		return entry, false
	}
	status, err := strconv.Atoi(statusStr)
	if err != nil {
		return entry, false
	}
	entry.status = status

	rest = strings.TrimSpace(rest)
	bodyStr, rest, _ := splitField(rest, ' ')
	if bodyStr == "-" || bodyStr == "" {
		entry.bodyBytes = 0
	} else {
		bodyBytes, err := strconv.Atoi(bodyStr)
		if err != nil {
			return entry, false
		}
		entry.bodyBytes = bodyBytes
	}

	// Combined format: optional referer and user-agent fields.
	if referer, remainder, ok := extractDelimited(rest, '"', '"'); ok {
		entry.referer = referer
		if userAgent, _, ok := extractDelimited(remainder, '"', '"'); ok {
			entry.userAgent = userAgent
		}
	}

	return entry, true
}

func parseRequestLine(request string) (method, uri, httpVer string) {
	parts := strings.Fields(request)
	switch len(parts) {
	case 0:
		return "", "", ""
	case 1:
		return parts[0], "", ""
	case 2:
		return parts[0], parts[1], ""
	default:
		return parts[0], parts[1], parts[2]
	}
}

// splitField splits s on the first occurrence of sep, returning the field
// before sep and the remainder after it.
func splitField(s string, sep byte) (field, rest string, ok bool) {
	idx := strings.IndexByte(s, sep)
	if idx < 0 {
		if s == "" {
			return "", "", false
		}
		return s, "", true
	}
	return s[:idx], s[idx+1:], true
}

// extractDelimited returns the content between the first open delimiter and the
// next close delimiter, along with the remainder of the string after close.
func extractDelimited(s string, open, close byte) (content, rest string, ok bool) {
	start := strings.IndexByte(s, open)
	if start < 0 {
		return "", s, false
	}
	end := strings.IndexByte(s[start+1:], close)
	if end < 0 {
		return "", s, false
	}
	end += start + 1
	return s[start+1 : end], s[end+1:], true
}
