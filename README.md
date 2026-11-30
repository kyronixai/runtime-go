# Kyronix Runtime SDK for Go (`runtime-go`)

Official server-side Go SDK for the **Kyronix AI Platform**. Provides high-performance, strongly-typed HTTP & SSE clients for connecting developer backend servers to `KyronixCore` (`api.kyronix.tech`).

---

## Features

- **Lifecycle Management**:
  - `POST /api/init-chat`: Provision fresh sessions in Valkey cache.
  - `POST /api/chat-init`: Cold-start warming from Postgres into Valkey when reopening an existing chat.
  - `POST /api/close-chat`: Triggers the teardown pipeline (flushes dirty chat state to Postgres, syncs organization microcredits, releases Valkey lease).
- **LLM Token Streaming**: Real-time Server-Sent Events (SSE) token parsing.
- **Agent Executions**: Run built-in or custom agents (`Run`, `Stream`, `RunCustomAgent`, `StreamCustomAgent`).
- **Session-Centric Interface**: Convenient `Session` objects with history tracking.

---

## Installation

```bash
go get github.com/kyronixai/runtime-go
```

---

## Quickstart

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/kyronixai/runtime-go"
)

func main() {
    client, err := runtime.NewClient(runtime.Config{
        APIKey:  "kyr_live_your_api_key_here",
        BaseURL: "https://api.kyronix.tech", // optional, defaults to https://api.kyronix.tech
    })
    if err != nil {
        log.Fatalf("Failed to initialize client: %v", err)
    }

    // 1. Initialize a new chat session
    session, err := client.InitChat(context.Background(), runtime.InitChatOptions{
        Agent: "coding",
    })
    if err != nil {
        log.Fatalf("InitChat failed: %v", err)
    }
    fmt.Printf("Chat initialized: %s\n", session.ID())

    // 2. Stream LLM tokens
    resp, err := session.Stream(context.Background(), runtime.StreamOptions{
        Input:    "Explain goroutines in 2 sentences.",
        Provider: "google",
        Model:    "gemini-2.5-flash",
        OnChunk: func(token string) error {
            fmt.Print(token)
            return nil
        },
    })
    if err != nil {
        log.Fatalf("Stream failed: %v", err)
    }
    fmt.Printf("\nCompleted! Execution: %s, Credits remaining: %.4f\n", resp.ExecutionID, resp.CreditsRemaining)

    // 3. Close session when user ends chat
    closeResp, err := session.Close(context.Background())
    if err != nil {
        log.Fatalf("Close failed: %v", err)
    }
    fmt.Printf("Session closed: %s (success: %t)\n", closeResp.Status, closeResp.Success)
}
```

---

## API Reference

### Lifecycle

- `client.InitChat(ctx, opts...)` $\rightarrow$ `POST /api/init-chat`: Provision a new chat session and returns a `*Session`.
- `client.LoadChat(ctx, sessionID)` $\rightarrow$ `POST /api/chat-init`: Load chat history from Postgres into Valkey.
- `client.CloseChat(ctx, sessionID)` $\rightarrow$ `POST /api/close-chat`: Cleanup session cache and trigger DB flush.
- `client.GetSession(sessionID)`: Retrieve a session handle by ID.

### Execution

- `client.Run(ctx, opts)` $\rightarrow$ `POST /api/run`: Synchronous agent execution.
- `client.Stream(ctx, opts)` $\rightarrow$ `POST /api/stream`: Real-time SSE streaming.
- `client.ListCustomAgents(ctx)` $\rightarrow$ `GET /api/customagents`: Retrieve all custom agents for the project.

---

## License

MIT
