// Package pco provides shared configuration for Planning Center API clients.
package pco

import (
	"time"

	"codeberg.org/jhot/go-sdk-base/httpclient"
)

// Config holds shared configuration for Planning Center API product clients.
// Construct with NewConfig and functional options.
type Config struct {
	opts []httpclient.ClientOption
}

// ConfigOption configures a Config at construction time.
type ConfigOption func(*Config)

// NewConfig creates a Config with the given options applied.
func NewConfig(opts ...ConfigOption) *Config {
	cfg := &Config{}
	for _, opt := range opts {
		opt(cfg)
	}
	return cfg
}

// Options returns the httpclient options stored in this config.
// Used by product sub-packages to construct their httpclient.Client.
func (c *Config) Options() []httpclient.ClientOption {
	return c.opts
}

// WithPAT configures HTTP Basic Auth using a Planning Center Personal Access Token.
// clientID and secret are the credentials shown on the developer dashboard.
func WithPAT(clientID, secret string) ConfigOption {
	return func(c *Config) {
		c.opts = append(c.opts, httpclient.WithBasicAuth(clientID, secret))
	}
}

// WithBearerToken configures Bearer token auth. Use this for OAuth access tokens.
func WithBearerToken(token string) ConfigOption {
	return func(c *Config) {
		c.opts = append(c.opts, httpclient.WithBearerToken(token))
	}
}

// WithUserAgent sets the User-Agent header. Required by Planning Center API policy.
// Recommended format: "AppName/Version (contact@email.com)"
func WithUserAgent(ua string) ConfigOption {
	return func(c *Config) {
		c.opts = append(c.opts, httpclient.WithUserAgent(ua))
	}
}

// WithTimeout sets the HTTP request timeout.
func WithTimeout(d time.Duration) ConfigOption {
	return func(c *Config) {
		c.opts = append(c.opts, httpclient.WithTimeout(d))
	}
}
