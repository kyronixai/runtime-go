package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestClientLifecycle(t *testing.T) {
	var initCalled, chatInitCalled, closeCalled, runCalled bool

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer test_key" {
			t.Errorf("expected Bearer test_key, got %s", auth)
		}

		switch r.URL.Path {
		case "/api/init-chat":
			initCalled = true
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(InitChatResponse{
				SessionID: "sess_123",
				Agent:     "coding",
				Status:    "ready",
			})

		case "/api/chat-init":
			chatInitCalled = true
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(ChatInitResponse{
				SessionID: "sess_123",
				Agent:     "coding",
				Status:    "ready",
				Version:   2,
			})

		case "/api/close-chat":
			closeCalled = true
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(CloseChatResponse{
				Success: true,
				Status:  "closed",
			})

		case "/api/agents/coding":
			runCalled = true
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(RunResponse{
				Response:         "<tool name=\"terminal\"><command>echo test</command></tool>",
				SessionID:        "sess_123",
				ExecutionID:      "exec_456",
				CreditsRemaining: 99.5,
			})

		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewClient(Config{
		APIKey:     "test_key",
		BaseURL:    server.URL,
		Timeout:    5 * time.Second,
		HTTPClient: server.Client(),
	})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	ctx := context.Background()

	// 1. Test InitChat
	sess, err := client.InitChat(ctx, InitChatOptions{Agent: "coding"})
	if err != nil {
		t.Fatalf("InitChat failed: %v", err)
	}
	if !initCalled || sess.ID() != "sess_123" {
		t.Errorf("InitChat unexpected state, id=%s", sess.ID())
	}

	// 2. Test Run within session
	runRes, err := sess.Run(ctx, RunOptions{Input: "hello agent"})
	if err != nil {
		t.Fatalf("sess.Run failed: %v", err)
	}
	if !runCalled || runRes.ExecutionID != "exec_456" {
		t.Errorf("sess.Run unexpected result: %+v", runRes)
	}

	// 3. Test LoadChat
	loadedSess, err := client.LoadChat(ctx, "sess_123")
	if err != nil {
		t.Fatalf("LoadChat failed: %v", err)
	}
	if !chatInitCalled || loadedSess.ID() != "sess_123" {
		t.Errorf("LoadChat unexpected state, id=%s", loadedSess.ID())
	}

	// 4. Test CloseChat
	closeRes, err := sess.Close(ctx)
	if err != nil {
		t.Fatalf("sess.Close failed: %v", err)
	}
	if !closeCalled || !closeRes.Success || closeRes.Status != "closed" {
		t.Errorf("CloseChat unexpected result: %+v", closeRes)
	}
}

func TestClientStreamSSE(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Fatal("expected flusher")
		}

		fmt.Fprintf(w, "data: {\"token\":\"Hello \"}\n\n")
		flusher.Flush()
		fmt.Fprintf(w, "data: {\"token\":\"World\"}\n\n")
		flusher.Flush()
		fmt.Fprintf(w, "data: {\"type\":\"done\",\"result\":{\"response\":\"Hello World\",\"sessionId\":\"sess_stream\",\"executionID\":\"exec_stream\"}}\n\n")
		flusher.Flush()
	}))
	defer server.Close()

	client, err := NewClient(Config{
		APIKey:     "test_key",
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	var chunks []string
	res, err := client.Stream(context.Background(), StreamOptions{
		Input: "start stream",
		OnChunk: func(token string) error {
			chunks = append(chunks, token)
			return nil
		},
	})
	if err != nil {
		t.Fatalf("Stream failed: %v", err)
	}

	if len(chunks) != 2 || chunks[0] != "Hello " || chunks[1] != "World" {
		t.Errorf("unexpected chunks: %v", chunks)
	}

	if res.SessionID != "sess_stream" || res.Response != "Hello World" {
		t.Errorf("unexpected stream result: %+v", res)
	}
}

func TestSessionHistoryAndParityMethods(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/init-chat":
			_ = json.NewEncoder(w).Encode(InitChatResponse{SessionID: "sess_p1", Agent: "coding", Status: "ready"})
		case "/api/chat-init":
			_ = json.NewEncoder(w).Encode(ChatInitResponse{SessionID: "sess_p1", Agent: "coding", Status: "ready"})
		case "/api/sessions/sess_p1":
			_ = json.NewEncoder(w).Encode(SessionData{
				ID:        "sess_p1",
				AgentSlug: "coding",
				Chat: []ChatMessage{
					{Role: "user", Content: "hi"},
					{Role: "assistant", Content: "hello"},
				},
			})
		case "/api/agents/research":
			_ = json.NewEncoder(w).Encode(RunResponse{Response: "ok", SessionID: "sess_p1"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewClient(Config{
		APIKey:     "test_key",
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	ctx := context.Background()
	sess, err := client.CreateSession(ctx, InitChatOptions{Agent: "coding"})
	if err != nil || sess.ID() != "sess_p1" {
		t.Fatalf("CreateSession failed: sess=%v err=%v", sess, err)
	}

	loaded, err := client.ChatInit(ctx, "sess_p1")
	if err != nil || loaded.ID() != "sess_p1" {
		t.Fatalf("ChatInit failed: loaded=%v err=%v", loaded, err)
	}

	msgs, err := client.GetSessionMessages(ctx, "sess_p1")
	if err != nil || len(msgs) != 2 || msgs[1].Content != "hello" {
		t.Fatalf("GetSessionMessages failed: msgs=%+v err=%v", msgs, err)
	}

	hist, err := client.GetSessionHistory(ctx, "sess_p1")
	if err != nil || hist.ID != "sess_p1" {
		t.Fatalf("GetSessionHistory failed: hist=%+v err=%v", hist, err)
	}

	resp, err := sess.SendWithOptions(ctx, "ping", RunOptions{Agent: "research", Model: "openai/gpt-oss-20b"})
	if err != nil || resp.Response != "ok" {
		t.Fatalf("SendWithOptions failed: resp=%+v err=%v", resp, err)
	}
}
