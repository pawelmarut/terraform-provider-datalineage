package client

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
)

const HostURL string = "https://datalineage.googleapis.com/v1/"

type DatalineageClient struct {
	host  string
	store map[string]*Config
}

func NewDatalineageClient(host string) (*DatalineageClient, error) {
	c := DatalineageClient{
		host:  HostURL,
		store: map[string]*Config{},
	}
	if host != "" {
		c.host = host
	}
	return &c, nil
}

// Create builds a configResourceModel from input and persists it via Patch.
func (c *DatalineageClient) Create(ctx context.Context, cfg *Config) (*Config, error) {
	if cfg == nil {
		return nil, errors.New("config is required")
	}
	if cfg.Name == "" {
		return nil, errors.New("config.name is required")
	}
	if _, exists := c.store[cfg.Name]; exists {
		return nil, fmt.Errorf("config already exists: %s", cfg.Name)
	}

	configResourceModel := &Config{
		Name:      cfg.Name,
		Ingestion: cfg.Ingestion,
	}

	// Use the common write path so returned data is what should be saved as state.
	return c.Patch(ctx, configResourceModel, nil)
}

func (c *DatalineageClient) Get(_ context.Context, name string) (*Config, error) {
	if name == "" {
		return nil, errors.New("name is required")
	}
	cfg, ok := c.store[name]

	if !ok {
		return nil, fmt.Errorf("config not found: %s", name)
	}
	out := *cfg

	return &out, nil
}

func (c *DatalineageClient) Patch(_ context.Context, cfg *Config, updateMask []string) (*Config, error) {
	if cfg == nil {
		return nil, errors.New("config is required")
	}
	if cfg.Name == "" {
		return nil, errors.New("config.name is required")
	}
	current, ok := c.store[cfg.Name]

	if !ok {
		current = &Config{Name: cfg.Name}
		c.store[cfg.Name] = current
	}

	if len(updateMask) == 0 {
		current.Ingestion = cfg.Ingestion
	} else {
		for _, f := range updateMask {
			switch f {
			case "ingestion":
				current.Ingestion = cfg.Ingestion
			case "name":
				// Ignore immutable/output field for mock simplicity.
			case "etag":
				// Ignore - etag is always server-generated
			default:
				return nil, fmt.Errorf("unsupported updateMask field: %s", f)
			}
		}
	}
	current.Etag = generateETag()

	out := *current
	return &out, nil
}

func generateETag() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return base64.StdEncoding.EncodeToString(b)
}
