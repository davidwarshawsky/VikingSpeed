package embedder

import (
	"context"
	"errors"
	"math"
)

// Errors
var (
	ErrEmbeddingFailed    = errors.New("embedding failed")
	ErrInvalidInput       = errors.New("invalid input for embedding")
	ErrUnsupportedModel    = errors.New("unsupported embedding model")
	ErrRateLimitExceeded  = errors.New("rate limit exceeded")
	ErrAuthenticationFailed = errors.New("authentication failed")
)

// EmbedderInterface defines the interface for embedding services
type EmbedderInterface interface {
	Embed(ctx context.Context, text string, options map[string]interface{}) (*EmbeddingResult, error)
	Model() string
	Provider() string
	Dimension() int
	Close() error
}

// EmbeddingResult represents the result of an embedding operation
type EmbeddingResult struct {
	DenseVector   []float32         `json:"dense_vector,omitempty"`
	SparseVector  map[string]float32 `json:"sparse_vector,omitempty"`
	Metadata      map[string]any      `json:"metadata,omitempty"`
	Usage         *UsageInfo          `json:"usage,omitempty"`
}

func (er *EmbeddingResult) IsDense() bool {
	return er.DenseVector != nil
}

func (er *EmbeddingResult) IsSparse() bool {
	return er.SparseVector != nil
}

// UsageInfo represents token usage information
type UsageInfo struct {
	PromptTokens     int `json:"prompt_tokens"`
	TotalTokens      int `json:"total_tokens"`
	BillingTokens    int `json:"billing_tokens,omitempty"`
}

// TruncateAndNormalize truncates and L2 normalizes an embedding vector
func TruncateAndNormalize(embedding []float32, dimension *int) []float32 {
	if dimension == nil || len(embedding) <= *dimension {
		return embedding
	}

	embedding = embedding[:*dimension]
	
	// L2 normalization
	norm := float32(0)
	for _, x := range embedding {
		norm += x * x
	}
	
	if norm > 0 {
		norm = float32(math.Sqrt(float64(norm)))
		for i := range embedding {
			embedding[i] /= norm
		}
	}
	
	return embedding
}

// MockEmbedder is a simple mock implementation for testing
type MockEmbedder struct {
	model     string
	provider  string
	dimension int
	closed    bool
}

func NewMockEmbedder(model, provider string, dimension int) *MockEmbedder {
	return &MockEmbedder{
		model:     model,
		provider:  provider,
		dimension: dimension,
	}
}

func (e *MockEmbedder) Embed(ctx context.Context, text string, options map[string]interface{}) (*EmbeddingResult, error) {
	if e.closed {
		return nil, errors.New("embedder is closed")
	}
	
	if text == "" {
		return nil, ErrInvalidInput
	}
	
	// Generate a simple mock embedding based on text hash
	embedding := make([]float32, e.dimension)
	hash := simpleHash(text)
	
	for i := range embedding {
		// Simple deterministic "embedding" for testing
		embedding[i] = float32((hash+i) % 1000) / 1000.0
	}
	
	return &EmbeddingResult{
		DenseVector: embedding,
		Metadata: map[string]any{
			"model":    e.model,
			"provider": e.provider,
		},
		Usage: &UsageInfo{
			PromptTokens: len(text) / 4, // Rough estimate
			TotalTokens:  len(text) / 4,
		},
	}, nil
}

func (e *MockEmbedder) Model() string {
	return e.model
}

func (e *MockEmbedder) Provider() string {
	return e.provider
}

func (e *MockEmbedder) Dimension() int {
	return e.dimension
}

func (e *MockEmbedder) Close() error {
	e.closed = true
	return nil
}

// simpleHash is a very simple hash function for testing
func simpleHash(s string) int {
	hash := 0
	for i := 0; i < len(s); i++ {
		hash = (hash*31 + int(s[i])) % 1000000
	}
	return hash
}