package runtime

import "time"

type ToolFormat string

const (
	ToolFormatKML  ToolFormat = "kml"
	ToolFormatJSON ToolFormat = "json"
)

type PendingApproval struct {
	ID         string          `json:"id"`
	ToolName   string          `json:"toolName"`
	ToolArgs   map[string]any  `json:"toolArgs,omitempty"`
	ToolCallID string          `json:"toolCallId,omitempty"`
	Status     string          `json:"status"`
}

type ToolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type ToolCall struct {
	ID       string           `json:"id,omitempty"`
	Type     string           `json:"type"`
	Function ToolCallFunction `json:"function"`
}

type RunOptions struct {
	Agent                string        `json:"agent,omitempty"`
	CustomAgentID        string        `json:"customAgentId,omitempty"`
	Input                string        `json:"input"`
	ProjectID            string        `json:"projectId,omitempty"`
	SessionID            string        `json:"sessionId,omitempty"`
	Provider             string        `json:"provider,omitempty"`
	Model                string        `json:"model,omitempty"`
	ResponseType         ToolFormat    `json:"responseType,omitempty"`
	ToolFormat           ToolFormat    `json:"toolFormat,omitempty"`
	SystemPromptOverride string        `json:"systemPromptOverride,omitempty"`
	Timeout              time.Duration `json:"-"`
}

type RunCustomAgentOptions struct {
	AgentID              string        `json:"agentId"`
	Input                string        `json:"input"`
	ProjectID            string        `json:"projectId,omitempty"`
	SessionID            string        `json:"sessionId,omitempty"`
	Provider             string        `json:"provider,omitempty"`
	Model                string        `json:"model,omitempty"`
	ResponseType         ToolFormat    `json:"responseType,omitempty"`
	ToolFormat           ToolFormat    `json:"toolFormat,omitempty"`
	SystemPromptOverride string        `json:"systemPromptOverride,omitempty"`
	Timeout              time.Duration `json:"-"`
}

type RunResponse struct {
	Response         string           `json:"response"`
	SessionID        string           `json:"sessionId"`
	ExecutionID      string           `json:"executionId"`
	CreditsRemaining float64          `json:"creditsRemaining"`
	WebSocketURL     string           `json:"websocketUrl,omitempty"`
	Provider         string           `json:"provider,omitempty"`
	Model            string           `json:"model,omitempty"`
	FallbackUsed     bool             `json:"fallbackUsed,omitempty"`
	ToolFormat       ToolFormat       `json:"toolFormat,omitempty"`
	ToolCalls        []ToolCall       `json:"toolCalls,omitempty"`
	ApprovalRequired *PendingApproval `json:"approvalRequired,omitempty"`
	Routed           bool             `json:"routed,omitempty"`
}

type StreamOptions struct {
	Agent                string                   `json:"agent,omitempty"`
	CustomAgentID        string                   `json:"customAgentId,omitempty"`
	Input                string                   `json:"input"`
	ProjectID            string                   `json:"projectId,omitempty"`
	SessionID            string                   `json:"sessionId,omitempty"`
	Provider             string                   `json:"provider,omitempty"`
	Model                string                   `json:"model,omitempty"`
	ResponseType         ToolFormat               `json:"responseType,omitempty"`
	ToolFormat           ToolFormat               `json:"toolFormat,omitempty"`
	SystemPromptOverride string                   `json:"systemPromptOverride,omitempty"`
	Timeout              time.Duration            `json:"-"`
	OnChunk              func(token string) error `json:"-"`
}

type InitChatOptions struct {
	Agent         string `json:"agent,omitempty"`
	CustomAgentID string `json:"customAgentId,omitempty"`
	ProjectID     string `json:"projectId,omitempty"`
}

type InitChatResponse struct {
	SessionID string `json:"sessionId"`
	Agent     string `json:"agent"`
	Status    string `json:"status"`
}

type ChatInitOptions struct {
	SessionID string `json:"sessionId"`
	ProjectID string `json:"projectId,omitempty"`
}

type ChatInitResponse struct {
	SessionID string `json:"sessionId"`
	Agent     string `json:"agent"`
	Status    string `json:"status"`
	Version   int    `json:"version,omitempty"`
}

type CloseChatRequest struct {
	SessionID string `json:"sessionId"`
}

type CloseChatResponse struct {
	Success bool   `json:"success"`
	Status  string `json:"status"`
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type SessionData struct {
	ID        string        `json:"id"`
	ProjectID string        `json:"projectId"`
	AgentSlug string        `json:"agentSlug"`
	Chat      []ChatMessage `json:"chat"`
	Version   int           `json:"version"`
	CreatedAt string        `json:"createdAt"`
	UpdatedAt string        `json:"updatedAt"`
}

type CustomAgentToolParam struct {
	Name            string   `json:"name"`
	Description     string   `json:"description,omitempty"`
	Params          []string `json:"params,omitempty"`
	Disabled        bool     `json:"disabled,omitempty"`
	RequireApproval bool     `json:"requireApproval,omitempty"`
}

type CustomAgentRecord struct {
	ID            string                 `json:"id"`
	AgentID       string                 `json:"agentId"`
	Name          string                 `json:"name"`
	Description   string                 `json:"description,omitempty"`
	ToolFormat    ToolFormat             `json:"toolFormat,omitempty"`
	PromptVersion int                    `json:"promptVersion,omitempty"`
	Tools         []CustomAgentToolParam `json:"tools,omitempty"`
	CreatedAt     string                 `json:"createdAt"`
}
