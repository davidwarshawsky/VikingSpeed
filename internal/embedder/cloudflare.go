package embedder

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"
)

// CloudflareEmbedder implements the EmbedderInterface for Cloudflare Workers AI
// Supports both bge-m3 and qwen3-embedding-0.6b models
type CloudflareEmbedder struct {
	apiKey       string
	accountID    string
	model        string
	provider    string
	dimension    int
	httpClient   *http.Client
	baseURL     string
}

// NewCloudflareEmbedder creates a new Cloudflare Workers AI embedder
// model can be "bge-m3" or "qwen3-embedding-0.6b"
func NewCloudflareEmbedder(apiKey, accountID, model string) (*CloudflareEmbedder, error) {
	var dimension int
	var fullModelName string
	
	switch model {
	case "bge-m3":
		fullModelName = "@cf/baai/bge-m3"
		dimension = 1024 // bge-m3 typically uses 1024 dimensions
	case "qwen3-embedding-0.6b":
		fullModelName = "@cf/qwen/qwen3-embedding-0.6b"
		dimension = 1024 // qwen3-embedding-0.6b typically uses 1024 dimensions
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedModel, model)
	}
	
	return &CloudflareEmbedder{
		apiKey:      apiKey,
		accountID:   accountID,
		model:       fullModelName,
		provider:   "cloudflare",
		dimension:   dimension,
		httpClient:  &http.Client{Timeout: 30 * time.Second},
		baseURL:    "https://api.cloudflare.com/client/v4/accounts",
	}, nil
}

func (e *CloudflareEmbedder) Model() string {
	return e.model
}

func (e *CloudflareEmbedder) Provider() string {
	return e.provider
}

func (e *CloudflareEmbedder) Dimension() int {
	return e.dimension
}

func (e *CloudflareEmbedder) Close() error {
	// Cloudflare embedder doesn't need special cleanup
	return nil
}

// EmbedRequest represents the request payload for Cloudflare Workers AI embedding API
type EmbedRequest struct {
	Text     interface{} `json:"text"` // Can be string or []string
	Pooling  string      `json:"pooling,omitempty"`
}

// EmbedResponse represents the response from Cloudflare Workers AI embedding API
type EmbedResponse struct {
	Result struct {
		Data     [][]float32 `json:"data"`
		Shape    []int      `json:"shape"`
		Meta     struct {
			CostMetricName1  string  `json:"cost_metric_name_1"`
			CostMetricValue1 float64 `json:"cost_metric_value_1"`
			Neurons          float64 `json:"neurons"`
		} `json:"meta"`
	} `json:"result"`
	Success bool `json:"success"`
	Errors  []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
	Messages []string `json:"messages"`
}

func (e *CloudflareEmbedder) Embed(ctx context.Context, text string, options map[string]interface{}) (*EmbeddingResult, error) {
	if text == "" {
		return nil, ErrInvalidInput
	}
	
	// Prepare request
	request := EmbedRequest{
		Text: text,
	}
	
	// Set pooling option if provided
	if pooling, ok := options["pooling"].(string); ok {
		request.Pooling = pooling
	} else {
		request.Pooling = "mean" // default pooling
	}
	
	// Build URL
	url := fmt.Sprintf("%s/%s/ai/run/%s", e.baseURL, e.accountID, e.model)
	
	// Marshal request
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}
	
	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(requestBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	
	// Set headers
	req.Header.Set("Authorization", "Bearer "+e.apiKey)
	req.Header.Set("Content-Type", "application/json")
	
	// Execute request
	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()
	
	// Check status code
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}
	
	// Debug: Log the raw response for debugging
	// rawBody, _ := io.ReadAll(resp.Body)
	// fmt.Printf("Raw response: %s\n", string(rawBody))
	// resp.Body = io.NopCloser(bytes.NewBuffer(rawBody))
	
	// Parse response
	var embedResp EmbedResponse
	if err := json.NewDecoder(resp.Body).Decode(&embedResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	
	// Check for API errors
	if !embedResp.Success && len(embedResp.Errors) > 0 {
		for _, err := range embedResp.Errors {
			if strings.Contains(err.Message, "rate limit") || strings.Contains(err.Message, "quota") {
				return nil, ErrRateLimitExceeded
			}
			if strings.Contains(err.Message, "auth") || strings.Contains(err.Message, "token") {
				return nil, ErrAuthenticationFailed
			}
			return nil, fmt.Errorf("%w: %s", ErrEmbeddingFailed, err.Message)
		}
	}
	
	// Extract embedding data from result
	if len(embedResp.Result.Data) == 0 || len(embedResp.Result.Data[0]) == 0 {
		return nil, fmt.Errorf("%w: empty embedding response", ErrEmbeddingFailed)
	}
	
	// Convert to float32 and ensure correct dimension
	embedding := make([]float32, len(embedResp.Result.Data[0]))
	copy(embedding, embedResp.Result.Data[0])
	
	// Normalize the embedding
	embedding = normalizeEmbedding(embedding)
	
	return &EmbeddingResult{
		DenseVector: embedding,
		Metadata: map[string]any{
			"model":     e.model,
			"provider":  e.provider,
			"pooling":   "mean", // bge-m3 uses mean pooling by default
			"shape":     embedResp.Result.Shape,
			"neurons":   embedResp.Result.Meta.Neurons,
			"input_tokens": embedResp.Result.Meta.CostMetricValue1,
		},
		Usage: &UsageInfo{
			PromptTokens: int(embedResp.Result.Meta.CostMetricValue1),
			TotalTokens:  int(embedResp.Result.Meta.CostMetricValue1),
			BillingTokens: int(embedResp.Result.Meta.CostMetricValue1),
		},
	}, nil
}

// normalizeEmbedding performs L2 normalization on the embedding vector
func normalizeEmbedding(embedding []float32) []float32 {
	if len(embedding) == 0 {
		return embedding
	}
	
	// Calculate L2 norm
	var norm float32
	for _, v := range embedding {
		norm += v * v
	}
	
	if norm > 0 {
		norm = float32(math.Sqrt(float64(norm)))
		for i := range embedding {
			embedding[i] /= norm
		}
	}
	
	return embedding
}

// EmbedBatch embeds multiple texts in a single API call
type BatchEmbedRequest struct {
	Texts    []string `json:"text"`
	Pooling  string   `json:"pooling,omitempty"`
}

func (e *CloudflareEmbedder) EmbedBatch(ctx context.Context, texts []string, options map[string]interface{}) ([]*EmbeddingResult, error) {
	if len(texts) == 0 {
		return nil, ErrInvalidInput
	}
	
	// Prepare batch request
	request := BatchEmbedRequest{
		Texts: texts,
	}
	
	// Set pooling option if provided
	if pooling, ok := options["pooling"].(string); ok {
		request.Pooling = pooling
	} else {
		request.Pooling = "mean" // default pooling
	}
	
	// Build URL
	url := fmt.Sprintf("%s/%s/ai/run/%s", e.baseURL, e.accountID, e.model)
	
	// Marshal request
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}
	
	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(requestBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	
	// Set headers
	req.Header.Set("Authorization", "Bearer "+e.apiKey)
	req.Header.Set("Content-Type", "application/json")
	
	// Execute request
	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()
	
	// Check status code
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}
	
	// Parse response
	var embedResp EmbedResponse
	if err := json.NewDecoder(resp.Body).Decode(&embedResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	
	// Check for API errors
	if !embedResp.Success && len(embedResp.Errors) > 0 {
		for _, err := range embedResp.Errors {
			if strings.Contains(err.Message, "rate limit") || strings.Contains(err.Message, "quota") {
				return nil, ErrRateLimitExceeded
			}
			if strings.Contains(err.Message, "auth") || strings.Contains(err.Message, "token") {
				return nil, ErrAuthenticationFailed
			}
			return nil, fmt.Errorf("%w: %s", ErrEmbeddingFailed, err.Message)
		}
	}
	
	// Convert embeddings to results
	results := make([]*EmbeddingResult, len(embedResp.Result.Data))
	for i, embedding := range embedResp.Result.Data {
		if len(embedding) == 0 {
			return nil, fmt.Errorf("%w: empty embedding at index %d", ErrEmbeddingFailed, i)
		}
		
		// Normalize the embedding
		normalized := normalizeEmbedding(embedding)
		
		results[i] = &EmbeddingResult{
			DenseVector: normalized,
			Metadata: map[string]any{
				"model":     e.model,
				"provider":  e.provider,
				"pooling":   "mean", // bge-m3 uses mean pooling by default
				"shape":     embedResp.Result.Shape,
				"batch_index": i,
				"neurons":   embedResp.Result.Meta.Neurons,
				"input_tokens": embedResp.Result.Meta.CostMetricValue1,
			},
			Usage: &UsageInfo{
				PromptTokens: int(embedResp.Result.Meta.CostMetricValue1),
				TotalTokens:  int(embedResp.Result.Meta.CostMetricValue1),
				BillingTokens: int(embedResp.Result.Meta.CostMetricValue1),
			},
		}
	}
	
	return results, nil
}
