package runtime

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestExecuteKmlOverWs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := AcceptWebSocket(w, r)
		if err != nil {
			t.Errorf("AcceptWebSocket error: %v", err)
			return
		}
		defer conn.Close()

		raw, err := conn.ReadMessage(r.Context())
		if err != nil {
			return
		}
		var req struct {
			Type        string `json:"type"`
			ExecutionID string `json:"executionId"`
			KMLResponse string `json:"kmlResponse"`
		}
		if err := json.Unmarshal(raw, &req); err != nil {
			t.Errorf("unmarshal request: %v", err)
			return
		}
		if req.Type != "kml_request" || !strings.Contains(req.KMLResponse, "read_file") {
			t.Errorf("unexpected kml_request: %+v", req)
			return
		}

		resp, _ := json.Marshal(map[string]any{
			"type":        "kml_result",
			"executionId": req.ExecutionID,
			"results": []KMLResult{
				{Tool: "read_file", Output: "hello", Success: true},
			},
		})
		_ = conn.WriteMessage(r.Context(), resp)
	}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	wsConn, err := DialWebSocket(ctx, wsURL)
	if err != nil {
		t.Fatalf("DialWebSocket failed: %v", err)
	}

	client, err := NewClient(Config{
		APIKey: "kyr_test_ws",
		WS:     wsConn,
	})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	defer client.Close()

	results, err := client.ExecuteKmlOverWs(ctx, `<tool name="read_file"><path>a.txt</path></tool>`)
	if err != nil {
		t.Fatalf("ExecuteKmlOverWs failed: %v", err)
	}
	if len(results) != 1 || results[0].Output != "hello" || !results[0].Success {
		t.Fatalf("unexpected results: %+v", results)
	}
}
