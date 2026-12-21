package runtime

import (
	"errors"
	"fmt"
	"net/http"
	"time"
)

const (
	DefaultBaseURL         = "https://api.kyronix.tech"
	DefaultTimeout         = 60 * time.Second
	DefaultMaxRetries      = 3
	DefaultMaxRetryBackoff = 10 * time.Second
	SDKVersion             = "1.0.0"
	UserAgent              = "kyronix-runtime-sdk-go/" + SDKVersion
)

var (
	ErrMissingAPIKey = errors.New("kyronix: apiKey is required for initialization")
)

type Config struct {
	APIKey          string
	BaseURL         string
	ProjectID       string
	Timeout         time.Duration
	MaxRetries      int
	MaxRetryBackoff time.Duration
	HTTPClient      *http.Client
	WS              WebSocketConn
}

func (c *Config) Validate() error {
	if c.APIKey == "" {
		return ErrMissingAPIKey
	}
	if c.BaseURL == "" {
		c.BaseURL = DefaultBaseURL
	}
	if c.Timeout <= 0 {
		c.Timeout = DefaultTimeout
	}
	if c.MaxRetries <= 0 {
		c.MaxRetries = DefaultMaxRetries
	}
	if c.MaxRetryBackoff <= 0 {
		c.MaxRetryBackoff = DefaultMaxRetryBackoff
	}
	if c.HTTPClient == nil {
		c.HTTPClient = &http.Client{
			Timeout: c.Timeout,
		}
	}
	return nil
}

type KyronixError struct {
	StatusCode int
	Message    string
	Details    any
}

func (e *KyronixError) Error() string {
	if e.StatusCode > 0 {
		return fmt.Sprintf("kyronix error (status %d): %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("kyronix error: %s", e.Message)
}
