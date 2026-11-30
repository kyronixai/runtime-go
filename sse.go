package runtime

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

type sseEvent struct {
	Type   string       `json:"type"`
	Token  string       `json:"token"`
	Result *RunResponse `json:"result,omitempty"`
	Error  string       `json:"error,omitempty"`
}

func parseSSEStream(reader io.Reader, onChunk func(token string) error) (*RunResponse, error) {
	scanner := bufio.NewScanner(reader)
	var finalResponse *RunResponse
	var accumulatedText strings.Builder

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || !strings.HasPrefix(line, "data:") {
			continue
		}

		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" || data == "[DONE]" {
			continue
		}

		var event sseEvent
		if err := json.Unmarshal([]byte(data), &event); err == nil {
			if event.Type == "error" {
				return nil, errors.New(event.Error)
			}
			if event.Type == "done" && event.Result != nil {
				finalResponse = event.Result
				continue
			}
			if event.Token != "" {
				accumulatedText.WriteString(event.Token)
				if onChunk != nil {
					if err := onChunk(event.Token); err != nil {
						return nil, err
					}
				}
			}
		} else {
			// Plain text chunk fallback
			accumulatedText.WriteString(data)
			if onChunk != nil {
				if err := onChunk(data); err != nil {
					return nil, err
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading sse stream: %w", err)
	}

	if finalResponse != nil {
		return finalResponse, nil
	}

	return &RunResponse{
		Response: accumulatedText.String(),
	}, nil
}
