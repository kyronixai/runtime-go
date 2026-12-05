package runtime

import (
	"context"
	"fmt"
)

type Session struct {
	client *Client
	id     string
}

func newSession(client *Client, id string) *Session {
	return &Session{
		client: client,
		id:     id,
	}
}

func (s *Session) ID() string {
	return s.id
}

func (s *Session) Load(ctx context.Context) (*Session, error) {
	return s.client.LoadChat(ctx, s.id)
}

func (s *Session) Close(ctx context.Context) (*CloseChatResponse, error) {
	return s.client.CloseChat(ctx, s.id)
}

func (s *Session) Run(ctx context.Context, options RunOptions) (*RunResponse, error) {
	options.SessionID = s.id
	return s.client.Run(ctx, options)
}

func (s *Session) Stream(ctx context.Context, options StreamOptions) (*RunResponse, error) {
	options.SessionID = s.id
	return s.client.Stream(ctx, options)
}

func (s *Session) Send(ctx context.Context, input string, agent ...string) (*RunResponse, error) {
	agentSlug := "coding"
	if len(agent) > 0 && agent[0] != "" {
		agentSlug = agent[0]
	}

	return s.client.Run(ctx, RunOptions{
		Agent:     agentSlug,
		Input:     input,
		SessionID: s.id,
	})
}

func (s *Session) SendWithOptions(ctx context.Context, input string, options RunOptions) (*RunResponse, error) {
	options.Input = input
	options.SessionID = s.id
	return s.client.Run(ctx, options)
}

func (s *Session) GetHistory(ctx context.Context) (*SessionData, error) {
	var data SessionData
	path := fmt.Sprintf("/api/sessions/%s", s.id)
	if err := s.client.get(ctx, path, &data); err != nil {
		return nil, err
	}
	return &data, nil
}

func (s *Session) GetMessages(ctx context.Context) ([]ChatMessage, error) {
	history, err := s.GetHistory(ctx)
	if err != nil {
		return nil, err
	}
	return history.Chat, nil
}
