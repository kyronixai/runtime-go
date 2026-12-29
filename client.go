package runtime

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	config Config
}

func NewClient(cfg Config) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Client{config: cfg}, nil
}

func (c *Client) GetConfig() Config {
	return c.config
}

func (c *Client) GetSession(sessionID string) *Session {
	return newSession(c, sessionID)
}

func (c *Client) CreateSession(ctx context.Context, options ...InitChatOptions) (*Session, error) {
	return c.InitChat(ctx, options...)
}

func (c *Client) ChatInit(ctx context.Context, sessionID string) (*Session, error) {
	return c.LoadChat(ctx, sessionID)
}

func (c *Client) GetSessionHistory(ctx context.Context, sessionID string) (*SessionData, error) {
	return c.GetSession(sessionID).GetHistory(ctx)
}

func (c *Client) GetSessionMessages(ctx context.Context, sessionID string) ([]ChatMessage, error) {
	return c.GetSession(sessionID).GetMessages(ctx)
}

func (c *Client) InitChat(ctx context.Context, options ...InitChatOptions) (*Session, error) {
	var opt InitChatOptions
	if len(options) > 0 {
		opt = options[0]
	}

	projectID := opt.ProjectID
	if projectID == "" {
		projectID = c.config.ProjectID
	}

	body := map[string]any{
		"agent":         opt.Agent,
		"customAgentId": opt.CustomAgentID,
	}
	if projectID != "" {
		body["projectId"] = projectID
	}

	var res InitChatResponse
	if err := c.post(ctx, "/api/init-chat", body, &res, 0); err != nil {
		return nil, err
	}

	return newSession(c, res.SessionID), nil
}

func (c *Client) LoadChat(ctx context.Context, sessionID string) (*Session, error) {
	body := map[string]any{
		"sessionId": sessionID,
	}
	if c.config.ProjectID != "" {
		body["projectId"] = c.config.ProjectID
	}

	var res ChatInitResponse
	if err := c.post(ctx, "/api/chat-init", body, &res, 0); err != nil {
		return nil, err
	}

	return newSession(c, res.SessionID), nil
}

func (c *Client) CloseChat(ctx context.Context, sessionID string) (*CloseChatResponse, error) {
	body := map[string]any{
		"sessionId": sessionID,
	}

	var res CloseChatResponse
	if err := c.post(ctx, "/api/close-chat", body, &res, 0); err != nil {
		return nil, err
	}

	return &res, nil
}

func (c *Client) Run(ctx context.Context, options RunOptions) (*RunResponse, error) {
	if options.CustomAgentID != "" {
		return c.RunCustomAgent(ctx, RunCustomAgentOptions{
			AgentID:              options.CustomAgentID,
			Input:                options.Input,
			ProjectID:            options.ProjectID,
			SessionID:            options.SessionID,
			Provider:             options.Provider,
			Model:                options.Model,
			ResponseType:         options.ResponseType,
			ToolFormat:           options.ToolFormat,
			SystemPromptOverride: options.SystemPromptOverride,
			Timeout:              options.Timeout,
		})
	}

	agentSlug := options.Agent
	if agentSlug == "" {
		agentSlug = "coding"
	}

	projectID := options.ProjectID
	if projectID == "" {
		projectID = c.config.ProjectID
	}

	body := map[string]any{
		"input":     options.Input,
		"sessionId": options.SessionID,
	}
	if projectID != "" {
		body["projectId"] = projectID
	}
	if options.Provider != "" {
		body["provider"] = options.Provider
	}
	if options.Model != "" {
		body["model"] = options.Model
	}

	path := fmt.Sprintf("/api/agents/%s", agentSlug)
	var res RunResponse
	if err := c.post(ctx, path, body, &res, options.Timeout); err != nil {
		return nil, err
	}

	return &res, nil
}

func (c *Client) RunCustomAgent(ctx context.Context, options RunCustomAgentOptions) (*RunResponse, error) {
	projectID := options.ProjectID
	if projectID == "" {
		projectID = c.config.ProjectID
	}

	body := map[string]any{
		"agentId":   options.AgentID,
		"input":     options.Input,
		"sessionId": options.SessionID,
	}
	if projectID != "" {
		body["projectId"] = projectID
	}
	if options.Provider != "" {
		body["provider"] = options.Provider
	}
	if options.Model != "" {
		body["model"] = options.Model
	}
	if options.ResponseType != "" {
		body["responseType"] = options.ResponseType
	}
	if options.ToolFormat != "" {
		body["toolFormat"] = options.ToolFormat
	}
	if options.SystemPromptOverride != "" {
		body["systemPromptOverride"] = options.SystemPromptOverride
	}

	var res RunResponse
	if err := c.post(ctx, "/api/customagents/run", body, &res, options.Timeout); err != nil {
		return nil, err
	}

	return &res, nil
}

func (c *Client) Stream(ctx context.Context, options StreamOptions) (*RunResponse, error) {
	if options.CustomAgentID != "" {
		return c.StreamCustomAgent(ctx, options)
	}

	agentSlug := options.Agent
	if agentSlug == "" {
		agentSlug = "coding"
	}

	projectID := options.ProjectID
	if projectID == "" {
		projectID = c.config.ProjectID
	}

	body := map[string]any{
		"input":     options.Input,
		"sessionId": options.SessionID,
		"stream":    true,
	}
	if projectID != "" {
		body["projectId"] = projectID
	}
	if options.Provider != "" {
		body["provider"] = options.Provider
	}
	if options.Model != "" {
		body["model"] = options.Model
	}

	path := fmt.Sprintf("/api/agents/%s", agentSlug)
	return c.stream(ctx, path, body, options.OnChunk, options.Timeout)
}

func (c *Client) StreamCustomAgent(ctx context.Context, options StreamOptions) (*RunResponse, error) {
	agentID := options.CustomAgentID
	if agentID == "" {
		agentID = options.Agent
	}

	projectID := options.ProjectID
	if projectID == "" {
		projectID = c.config.ProjectID
	}

	body := map[string]any{
		"agentId":   agentID,
		"input":     options.Input,
		"sessionId": options.SessionID,
		"stream":    true,
	}
	if projectID != "" {
		body["projectId"] = projectID
	}
	if options.Provider != "" {
		body["provider"] = options.Provider
	}
	if options.Model != "" {
		body["model"] = options.Model
	}
	if options.ResponseType != "" {
		body["responseType"] = options.ResponseType
	}
	if options.ToolFormat != "" {
		body["toolFormat"] = options.ToolFormat
	}
	if options.SystemPromptOverride != "" {
		body["systemPromptOverride"] = options.SystemPromptOverride
	}

	return c.stream(ctx, "/api/customagents/run", body, options.OnChunk, options.Timeout)
}

func (c *Client) ListCustomAgents(ctx context.Context) ([]CustomAgentRecord, error) {
	var records []CustomAgentRecord
	if err := c.get(ctx, "/api/customagents", &records); err != nil {
		return nil, err
	}
	return records, nil
}

func (c *Client) Session(id string) *Session {
	return newSession(c, id)
}

func newTurnID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func isRetryableStatus(code int) bool {
	return code == http.StatusTooManyRequests || code == http.StatusServiceUnavailable
}

func (c *Client) retryDelay(attempt int, retryAfterHeader string) time.Duration {
	maxBackoff := c.config.MaxRetryBackoff
	if maxBackoff <= 0 {
		maxBackoff = DefaultMaxRetryBackoff
	}
	if raw := strings.TrimSpace(retryAfterHeader); raw != "" {
		if secs, err := strconv.Atoi(raw); err == nil && secs > 0 {
			d := time.Duration(secs) * time.Second
			if d > maxBackoff {
				d = maxBackoff
			}
			return d
		}
	}
	base := 200 * time.Millisecond
	for i := 0; i < attempt; i++ {
		base *= 2
		if base >= maxBackoff {
			base = maxBackoff
			break
		}
	}
	jitterMax := int64(base/4) + 1
	if n, err := rand.Int(rand.Reader, big.NewInt(jitterMax)); err == nil {
		d := base + time.Duration(n.Int64())
		if d > maxBackoff {
			return maxBackoff
		}
		return d
	}
	return base
}

func (c *Client) post(ctx context.Context, path string, body any, target any, timeout time.Duration) error {
	turnID := newTurnID()
	if m, ok := body.(map[string]any); ok {
		if existing, has := m["turnId"].(string); has && existing != "" {
			turnID = existing
		} else {
			m["turnId"] = turnID
		}
	}

	jsonBytes, err := json.Marshal(body)
	if err != nil {
		return err
	}

	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	maxAttempts := c.config.MaxRetries
	if maxAttempts <= 0 {
		maxAttempts = DefaultMaxRetries
	}
	url := strings.TrimRight(c.config.BaseURL, "/") + path

	for attempt := 0; attempt < maxAttempts; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(jsonBytes))
		if err != nil {
			return err
		}

		req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", turnID)
		req.Header.Set("User-Agent", UserAgent)

		resp, err := c.config.HTTPClient.Do(req)
		if err != nil {
			return err
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			defer resp.Body.Close()
			if target != nil {
				return json.NewDecoder(resp.Body).Decode(target)
			}
			return nil
		}

		retryAfter := resp.Header.Get("Retry-After")
		retErr := c.handleErrorResponse(resp)
		_ = resp.Body.Close()

		if !isRetryableStatus(resp.StatusCode) || attempt+1 >= maxAttempts {
			return retErr
		}

		timer := time.NewTimer(c.retryDelay(attempt, retryAfter))
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return nil
}

func (c *Client) get(ctx context.Context, path string, target any) error {
	url := strings.TrimRight(c.config.BaseURL, "/") + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", UserAgent)

	resp, err := c.config.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return c.handleErrorResponse(resp)
	}

	if target != nil {
		return json.NewDecoder(resp.Body).Decode(target)
	}
	return nil
}

func (c *Client) stream(ctx context.Context, path string, body any, onChunk func(token string) error, timeout time.Duration) (*RunResponse, error) {
	turnID := newTurnID()
	if m, ok := body.(map[string]any); ok {
		if existing, has := m["turnId"].(string); has && existing != "" {
			turnID = existing
		} else {
			m["turnId"] = turnID
		}
	}

	jsonBytes, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	maxAttempts := c.config.MaxRetries
	if maxAttempts <= 0 {
		maxAttempts = DefaultMaxRetries
	}
	url := strings.TrimRight(c.config.BaseURL, "/") + path

	for attempt := 0; attempt < maxAttempts; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(jsonBytes))
		if err != nil {
			return nil, err
		}

		req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "text/event-stream")
		req.Header.Set("Idempotency-Key", turnID)
		req.Header.Set("User-Agent", UserAgent)

		resp, err := c.config.HTTPClient.Do(req)
		if err != nil {
			return nil, err
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			defer resp.Body.Close()
			// Never retry once the SSE response has started streaming.
			return parseSSEStream(resp.Body, onChunk)
		}

		retryAfter := resp.Header.Get("Retry-After")
		retErr := c.handleErrorResponse(resp)
		_ = resp.Body.Close()

		if !isRetryableStatus(resp.StatusCode) || attempt+1 >= maxAttempts {
			return nil, retErr
		}

		timer := time.NewTimer(c.retryDelay(attempt, retryAfter))
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
	return nil, nil
}

func (c *Client) handleErrorResponse(resp *http.Response) error {
	bodyBytes, _ := io.ReadAll(resp.Body)
	var errData struct {
		Error   string `json:"error"`
		Message string `json:"message"`
		Details any    `json:"details"`
	}

	msg := string(bodyBytes)
	if err := json.Unmarshal(bodyBytes, &errData); err == nil {
		if errData.Error != "" {
			msg = errData.Error
		} else if errData.Message != "" {
			msg = errData.Message
		}
	}

	return &KyronixError{
		StatusCode: resp.StatusCode,
		Message:    msg,
		Details:    errData.Details,
	}
}
