package interaction

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
)

// StreamWriter writes interactions as NDJSON to a writer.
type StreamWriter struct {
	w io.Writer
}

// NewStreamWriter creates a writer for NDJSON interaction streams.
func NewStreamWriter(w io.Writer) *StreamWriter {
	return &StreamWriter{w: w}
}

// Write writes a single interaction as an NDJSON line.
func (sw *StreamWriter) Write(i Interaction) error {
	data, err := i.MarshalNDJSON()
	if err != nil {
		return fmt.Errorf("marshal interaction: %w", err)
	}
	if _, err := sw.w.Write(data); err != nil {
		return err
	}
	if _, err := sw.w.Write([]byte("\n")); err != nil {
		return err
	}
	return nil
}

// StreamReader reads interactions from an NDJSON stream.
type StreamReader struct {
	scanner *bufio.Scanner
}

// NewStreamReader creates a reader for NDJSON interaction streams.
func NewStreamReader(r io.Reader) *StreamReader {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 10*1024*1024)
	return &StreamReader{scanner: scanner}
}

// Read reads the next interaction from the stream.
func (sr *StreamReader) Read() (Interaction, error) {
	if !sr.scanner.Scan() {
		if err := sr.scanner.Err(); err != nil {
			return Interaction{}, err
		}
		return Interaction{}, io.EOF
	}
	line := sr.scanner.Bytes()
	if len(line) == 0 {
		return Interaction{}, nil
	}
	var i Interaction
	if err := json.Unmarshal(line, &i); err != nil {
		return Interaction{}, fmt.Errorf("decode interaction: %w", err)
	}
	return i, nil
}

// StreamToChannel reads interactions from a reader and sends them to a channel.
func StreamToChannel(ctx context.Context, r io.Reader) (<-chan Interaction, error) {
	ch := make(chan Interaction)
	go func() {
		defer close(ch)
		reader := NewStreamReader(r)
		for {
			if ctx.Err() != nil {
				return
			}
			i, err := reader.Read()
			if err == io.EOF {
				return
			}
			if err != nil {
				return
			}
			if i.ID == "" && len(i.Request.Body) == 0 && i.Protocol == "" {
				continue
			}
			select {
			case ch <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch, nil
}
