package interaction

import (
	"encoding/json"
	"time"
	"unicode/utf8"
)

// Protocol identifiers for canonical interactions.
const (
	ProtocolHTTP     = "http"
	ProtocolGraphQL  = "graphql"
	ProtocolGRPC     = "grpc"
	ProtocolWebSocket = "websocket"
	ProtocolKafka    = "kafka"
	ProtocolNATS     = "nats"
	ProtocolAMQP     = "amqp"
)

// Payload holds protocol-neutral request or response data.
type Payload struct {
	Headers    map[string]string `json:"headers,omitempty"`
	Body       []byte            `json:"body,omitempty"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

// MarshalJSON encodes body as a UTF-8 string when valid for readable NDJSON.
func (p Payload) MarshalJSON() ([]byte, error) {
	type payloadJSON struct {
		Headers    map[string]string `json:"headers,omitempty"`
		Body       interface{}       `json:"body,omitempty"`
		Attributes map[string]string `json:"attributes,omitempty"`
	}
	out := payloadJSON{
		Headers:    p.Headers,
		Attributes: p.Attributes,
	}
	if len(p.Body) > 0 {
		if utf8.Valid(p.Body) {
			out.Body = string(p.Body)
		} else {
			out.Body = p.Body
		}
	}
	return json.Marshal(out)
}

// UnmarshalJSON accepts body as a JSON string or base64-encoded bytes.
func (p *Payload) UnmarshalJSON(data []byte) error {
	type payloadJSON struct {
		Headers    map[string]string `json:"headers,omitempty"`
		Body       json.RawMessage   `json:"body,omitempty"`
		Attributes map[string]string `json:"attributes,omitempty"`
	}
	var aux payloadJSON
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	p.Headers = aux.Headers
	p.Attributes = aux.Attributes
	if len(aux.Body) == 0 {
		p.Body = nil
		return nil
	}
	switch aux.Body[0] {
	case '"':
		var s string
		if err := json.Unmarshal(aux.Body, &s); err != nil {
			return err
		}
		p.Body = []byte(s)
	default:
		if err := json.Unmarshal(aux.Body, &p.Body); err != nil {
			return err
		}
	}
	return nil
}

// Clone returns a deep copy of the payload.
func (p Payload) Clone() Payload {
	out := Payload{
		Headers:    cloneStringMap(p.Headers),
		Body:       append([]byte(nil), p.Body...),
		Attributes: cloneStringMap(p.Attributes),
	}
	return out
}

// Interaction is the canonical protocol-neutral interaction model.
type Interaction struct {
	ID        string            `json:"id"`
	Timestamp time.Time         `json:"timestamp"`
	Protocol  string            `json:"protocol"`
	Service   string            `json:"service,omitempty"`
	Operation string            `json:"operation,omitempty"`
	Request   Payload           `json:"request"`
	Response  *Payload          `json:"response,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// Clone returns a deep copy of the interaction.
func (i Interaction) Clone() Interaction {
	out := Interaction{
		ID:        i.ID,
		Timestamp: i.Timestamp,
		Protocol:  i.Protocol,
		Service:   i.Service,
		Operation: i.Operation,
		Request:   i.Request.Clone(),
		Metadata:  cloneStringMap(i.Metadata),
	}
	if i.Response != nil {
		r := i.Response.Clone()
		out.Response = &r
	}
	return out
}

// Validate checks required fields on an interaction.
func (i Interaction) Validate() error {
	if i.ID == "" {
		return ErrMissingID
	}
	if i.Protocol == "" {
		return ErrMissingProtocol
	}
	if i.Timestamp.IsZero() {
		return ErrMissingTimestamp
	}
	return nil
}

// MarshalNDJSON serializes the interaction as a single NDJSON line.
func (i Interaction) MarshalNDJSON() ([]byte, error) {
	return json.Marshal(i)
}

func cloneStringMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
