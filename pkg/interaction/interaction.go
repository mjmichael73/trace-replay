package interaction

import (
	"encoding/json"
	"time"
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
