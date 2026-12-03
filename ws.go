package runtime

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/coder/websocket"
)

// WebSocketConn abstracts any WebSocket connection used by the Runtime SDK.
type WebSocketConn interface {
	ReadMessage(ctx context.Context) ([]byte, error)
	WriteMessage(ctx context.Context, data []byte) error
	Close() error
}

// KMLResult mirrors a single tool execution outcome returned by the Executor SDK over WebSocket.
type KMLResult struct {
	Tool    string            `json:"tool"`
	Args    map[string]string `json:"args,omitempty"`
	Output  string            `json:"output,omitempty"`
	Success bool              `json:"success"`
	Error   string            `json:"error,omitempty"`
}

type coderWSConn struct {
	conn *websocket.Conn
	mu   sync.Mutex
}

func (w *coderWSConn) ReadMessage(ctx context.Context) ([]byte, error) {
	_, data, err := w.conn.Read(ctx)
	return data, err
}

func (w *coderWSConn) WriteMessage(ctx context.Context, data []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.conn.Write(ctx, websocket.MessageText, data)
}

func (w *coderWSConn) Close() error {
	return w.conn.Close(websocket.StatusNormalClosure, "closed")
}

// WrapWebSocket wraps an existing *websocket.Conn as a runtime.WebSocketConn.
func WrapWebSocket(conn *websocket.Conn) WebSocketConn {
	return &coderWSConn{conn: conn}
}

// DialWebSocket dials a WebSocket server or relay URL and returns a WebSocketConn.
func DialWebSocket(ctx context.Context, wsURL string, headers ...http.Header) (WebSocketConn, error) {
	var opts *websocket.DialOptions
	if len(headers) > 0 && headers[0] != nil {
		opts = &websocket.DialOptions{HTTPHeader: headers[0]}
	}
	conn, _, err := websocket.Dial(ctx, wsURL, opts)
	if err != nil {
		return nil, err
	}
	conn.SetReadLimit(16 * 1024 * 1024)
	return WrapWebSocket(conn), nil
}

// AcceptWebSocket upgrades an incoming HTTP request to a WebSocketConn.
func AcceptWebSocket(w http.ResponseWriter, r *http.Request) (WebSocketConn, error) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		return nil, err
	}
	conn.SetReadLimit(16 * 1024 * 1024)
	return WrapWebSocket(conn), nil
}

// SetWebSocket attaches or replaces the WebSocket instance on the Client.
func (c *Client) SetWebSocket(ws WebSocketConn) {
	c.config.WS = ws
}

// Close closes the attached WebSocket connection if configured.
func (c *Client) Close() error {
	if c.config.WS != nil {
		return c.config.WS.Close()
	}
	return nil
}

// ExecuteKmlOverWs dispatches KML tool calls over the configured WebSocket instance
// and awaits the matching kml_result payload from the connected Executor SDK.
func (c *Client) ExecuteKmlOverWs(ctx context.Context, kmlResponse string) ([]KMLResult, error) {
	if c.config.WS == nil {
		return nil, errors.New("kyronix: WebSocket instance is not configured in runtime client")
	}

	execID := randomExecutionID()
	reqPayload := map[string]any{
		"type":        "kml_request",
		"executionId": execID,
		"kmlResponse": kmlResponse,
	}
	rawReq, err := json.Marshal(reqPayload)
	if err != nil {
		return nil, err
	}

	if err := c.config.WS.WriteMessage(ctx, rawReq); err != nil {
		return nil, fmt.Errorf("kyronix: failed to send kml_request over WebSocket: %w", err)
	}

	for {
		msgBytes, err := c.config.WS.ReadMessage(ctx)
		if err != nil {
			return nil, fmt.Errorf("kyronix: failed reading kml_result from WebSocket: %w", err)
		}

		var msg struct {
			Type        string      `json:"type"`
			ExecutionID string      `json:"executionId"`
			Results     []KMLResult `json:"results"`
			Error       string      `json:"error"`
		}
		if json.Unmarshal(msgBytes, &msg) != nil {
			continue
		}
		if msg.Type == "kml_result" && msg.ExecutionID == execID {
			if msg.Error != "" {
				return nil, fmt.Errorf("kyronix: executor error: %s", msg.Error)
			}
			return msg.Results, nil
		}
	}
}

func randomExecutionID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return "exec_" + hex.EncodeToString(b)
}
