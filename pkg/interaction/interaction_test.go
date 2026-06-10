package interaction

import (
	"encoding/json"
	"testing"
	"time"
)

func TestInteractionValidate(t *testing.T) {
	valid := Interaction{
		ID:        "abc",
		Timestamp: time.Now(),
		Protocol:  ProtocolHTTP,
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid: %v", err)
	}

	missingID := Interaction{Protocol: ProtocolHTTP, Timestamp: time.Now()}
	if err := missingID.Validate(); err != ErrMissingID {
		t.Fatalf("expected ErrMissingID, got %v", err)
	}
}

func TestInteractionClone(t *testing.T) {
	orig := Interaction{
		ID:        "1",
		Timestamp: time.Unix(100, 0),
		Protocol:  ProtocolHTTP,
		Request: Payload{
			Headers: map[string]string{"Host": "example.com"},
			Body:    []byte("body"),
		},
		Response: &Payload{Body: []byte("resp")},
		Metadata: map[string]string{"tag": "tenant=abc"},
	}
	clone := orig.Clone()
	clone.Request.Headers["Host"] = "changed"
	clone.Metadata["tag"] = "changed"

	if orig.Request.Headers["Host"] != "example.com" {
		t.Fatal("clone should not mutate original headers")
	}
	if orig.Metadata["tag"] != "tenant=abc" {
		t.Fatal("clone should not mutate original metadata")
	}
}

func TestPayloadJSONStringBody(t *testing.T) {
	line := []byte(`{"headers":{"Accept":"json"},"body":"{\"query\":\"GetUser\"}","attributes":{"url":"/graphql"}}`)
	var p Payload
	if err := json.Unmarshal(line, &p); err != nil {
		t.Fatal(err)
	}
	if string(p.Body) != `{"query":"GetUser"}` {
		t.Fatalf("unexpected body: %s", p.Body)
	}
	encoded, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var round Payload
	if err := json.Unmarshal(encoded, &round); err != nil {
		t.Fatal(err)
	}
	if string(round.Body) != string(p.Body) {
		t.Fatalf("round-trip failed: %s", round.Body)
	}
}

func TestMarshalNDJSON(t *testing.T) {
	i := Interaction{
		ID:        "x",
		Timestamp: time.Unix(0, 0).UTC(),
		Protocol:  ProtocolHTTP,
	}
	data, err := i.MarshalNDJSON()
	if err != nil {
		t.Fatal(err)
	}
	var decoded Interaction
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.ID != "x" {
		t.Fatalf("expected id x, got %s", decoded.ID)
	}
}
