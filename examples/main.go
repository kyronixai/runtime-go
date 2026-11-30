package main

import (
	"context"
	"fmt"
	"log"

	"github.com/kyronixai/runtime-go"
)

func main() {
	client, err := runtime.NewClient(runtime.Config{
		APIKey:  "kyr_live_sample_key",
		BaseURL: "https://api.kyronix.tech",
	})
	if err != nil {
		log.Fatalf("Failed to initialize client: %v", err)
	}

	// 1. Initialize a new chat session (provisions Valkey session)
	session, err := client.InitChat(context.Background(), runtime.InitChatOptions{
		Agent: "coding",
	})
	if err != nil {
		log.Printf("InitChat note: %v", err)
		return
	}
	fmt.Printf("Chat initialized with Session ID: %s\n", session.ID())

	// 2. Stream tokens
	fmt.Println("Streaming response from KyronixCore...")
	resp, err := session.Stream(context.Background(), runtime.StreamOptions{
		Input:    "Explain goroutines in two sentences.",
		Provider: "google",
		Model:    "gemini-2.5-flash",
		OnChunk: func(token string) error {
			fmt.Print(token)
			return nil
		},
	})
	if err != nil {
		log.Printf("Stream note: %v", err)
	} else {
		fmt.Printf("\nStream complete! Execution ID: %s, Credits remaining: %.4f\n", resp.ExecutionID, resp.CreditsRemaining)
	}

	// 3. Close session (triggers background teardown, Postgres flush, Valkey cleanup)
	closeResp, err := session.Close(context.Background())
	if err != nil {
		log.Printf("CloseChat note: %v", err)
	} else {
		fmt.Printf("Session closed (success: %t, status: %s)\n", closeResp.Success, closeResp.Status)
	}
}
