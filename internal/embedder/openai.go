package embedder

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// OpenAIEmbedder implements the OpenAI embedding API
type OpenAIEmbedder struct {
	model     string
	apiKey    string
	baseURL   string
	dimension int
	client    *http.Client
	closed    bool
}

// OpenAIEmbeddingRequest represents the request to OpenAI embedding API
type OpenAIEmbeddingRequest struct {
	Input     interface{} `json:"input"`
	Model     string      `json:"model"`
	EncodingFormat string `json:"encoding_format,omitempty"`
	Dimensions *int       `json:"dimensions,omitempty"`
	User      string      `json:"user,omitempty"`
}

// OpenAIEmbeddingResponse represents the response from OpenAI embedding API
type OpenAIEmbeddingResponse struct {
	Object string `json:"object"`
	Data   []struct {
		Object    string    `json:"object"`
		Index     int       `json:"index"`
		Embedding  []float32 `json:"embedding"`
	} `json:"data"`
	Model string `json:"model"`
	Usage struct {
		PromptTokens int `json:"prompt_tokens"`
		TotalTokens  int `json:"total_tokens"`
	} `json:"usage"`
}

func NewOpenAIEmbedder(apiKey, model string, options map[string]interface{}) (*OpenAIEmbedder, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("%w: OpenAI API key is required", ErrAuthenticationFailed)
	}
	
	if model == "" {
		model = "text-embedding-ada-002"
	}
	
	dimension := 1536 // Default for text-embedding-ada-002
	if model == "text-embedding-3-small" {
		dimension = 512
	} else if model == "text-embedding-3-large" {
		dimension = 3072
	}
	
	// Allow override via options
	if dim, ok := options["dimensions"].(int); ok && dim > 0 {
		dimension = dim
	}
	
	baseURL := "https://api.openai.com/v1"
	if url, ok := options["base_url"].(string); ok && url != "" {
		baseURL = strings.TrimRight(url, "/")
	}
	
	return &OpenAIEmbedder{
		model:     model,
		apiKey:    apiKey,
		baseURL:   baseURL,
		dimension: dimension,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

func (e *OpenAIEmbedder) Embed(ctx context.Context, text string, options map[string]interface{}) (*EmbeddingResult, error) {
	if e.closed {
		return nil, errors.New("embedder is closed")
	}
	
	if text == "" {
		return nil, ErrInvalidInput
	}
	
	// Prepare request
	request := OpenAIEmbeddingRequest{
		Input:     text,
		Model:     e.model,
		EncodingFormat: "float",
	}
	
	// Set dimensions if specified
	if dim, ok := options["dimensions"].(int); ok && dim > 0 {
		request.Dimensions = &dim
	}
	
	// Set user if specified
	if user, ok := options["user"].(string); ok && user != "" {
		request.User = user
	}
	
	// Marshal request
	reqBody, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to marshal request: %v", ErrEmbeddingFailed, err)
	}
	
	// Create HTTP request
	url := fmt.Sprintf("%s/embeddings", e.baseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(string(reqBody)))
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %v", ErrEmbeddingFailed, err)
	}
	
	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", e.apiKey))
	
	// Execute request
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %v", ErrEmbeddingFailed, err)
	}
	defer resp.Body.Close()
	
	// Check status code
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("%w: API returned status %d: %s", ErrEmbeddingFailed, resp.StatusCode, string(body))
	}
	
	// Parse response
	var response OpenAIEmbeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("%w: failed to parse response: %v", ErrEmbeddingFailed, err)
	}
	
	// Validate response
	if len(response.Data) == 0 {
		return nil, fmt.Errorf("%w: no embedding data returned", ErrEmbeddingFailed)
	}
	
	// Extract embedding
	embedding := response.Data[0].Embedding
	
	// Apply truncation and normalization if requested
	if dim, ok := options["dimensions"].(int); ok && dim > 0 && len(embedding) > dim {
		embedding = TruncateAndNormalize(embedding, &dim)
	}
	
	return &EmbeddingResult{
		DenseVector: embedding,
		Metadata: map[string]any{
			"model":    response.Model,
			"provider": "openai",
		},
		Usage: &UsageInfo{
			PromptTokens: response.Usage.PromptTokens,
			TotalTokens:  response.Usage.TotalTokens,
		},
	}, nil
}

func (e *OpenAIEmbedder) Model() string {
	return e.model
}

func (e *OpenAIEmbedder) Provider() string {
	return "openai"
}

func (e *OpenAIEmbedder) Dimension() int {
	return e.dimension
}

func (e *OpenAIEmbedder) Close() error {
	e.closed = true
	return nil
}