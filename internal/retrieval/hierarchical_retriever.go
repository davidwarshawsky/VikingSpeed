package retrieval

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/volcengine/vikingspeed/go/internal/vectordb"
)

// Errors
var (
	ErrRetrievalFailed      = errors.New("retrieval failed")
	ErrNoResultsFound       = errors.New("no results found")
	ErrInvalidQuery        = errors.New("invalid query")
	ErrRerankFailed        = errors.New("rerank failed")
	ErrMaxRoundsExceeded   = errors.New("max convergence rounds exceeded")
)

// RetrieverMode defines the retrieval mode
type RetrieverMode string

const (
	ModeThinking RetrieverMode = "thinking"
	ModeQuick    RetrieverMode = "quick"
)

// RetrievalResult represents a single retrieval result
type RetrievalResult struct {
	ID       string                 `json:"id"`
	URI     string                 `json:"uri"`
	Score   float32                `json:"score"`
	Content string                 `json:"content"`
	Level   int                    `json:"level"`
	Type    string                 `json:"type"`
	Metadata map[string]interface{} `json:"metadata"`
}

// RetrievalResponse represents the complete retrieval response
type RetrievalResponse struct {
	Results     []RetrievalResult `json:"results"`
	Stats       RetrievalStats    `json:"stats"`
	Mode        RetrieverMode     `json:"mode"`
	Query       string            `json:"query"`
	TotalCount  int               `json:"total_count"`
}

// RetrievalStats contains statistics about the retrieval operation
type RetrievalStats struct {
	CollectionCount int     `json:"collection_count"`
	VectorCount     int     `json:"vector_count"`
	RetrievedCount  int     `json:"retrieved_count"`
	RerankedCount   int     `json:"reranked_count"`
	LatencyMs       float64 `json:"latency_ms"`
	ConvergenceRounds int `json:"convergence_rounds"`
}

// HierarchicalRetriever implements hierarchical retrieval with directory-based search
type HierarchicalRetriever struct {
	vectorDB      vectordb.VectorDBInterface
	embedder      EmbedderInterface
	mode          RetrieverMode
	maxRounds     int
	directoryBoost float32
	mu            sync.Mutex
}

// EmbedderInterface defines the interface for embedders used in retrieval
type EmbedderInterface interface {
	Embed(ctx context.Context, text string, options map[string]interface{}) (*vectordb.EmbeddingResult, error)
	Dimension() int
}

// NewHierarchicalRetriever creates a new hierarchical retriever
func NewHierarchicalRetriever(db vectordb.VectorDBInterface, embedder EmbedderInterface) *HierarchicalRetriever {
	return &HierarchicalRetriever{
		vectorDB:      db,
		embedder:      embedder,
		mode:          ModeThinking,
		maxRounds:     3,
		directoryBoost: 1.2,
	}
}

// SetMode sets the retrieval mode
func (r *HierarchicalRetriever) SetMode(mode RetrieverMode) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.mode = mode
}

// Retrieve performs hierarchical retrieval
func (r *HierarchicalRetriever) Retrieve(ctx context.Context, query string, topK int, options map[string]interface{}) (*RetrievalResponse, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if query == "" {
		return nil, ErrInvalidQuery
	}

	// Embed the query
	startTime := time.Now()
	
	embeddingResult, err := r.embedder.Embed(ctx, query, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRetrievalFailed, err)
	}

	// Get the default collection
	collection, err := r.vectorDB.GetCollection(ctx, "default")
	if err != nil {
		// Create collection if it doesn't exist
		collection, err = r.vectorDB.CreateCollection(ctx, "default", r.embedder.Dimension(), nil)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrRetrievalFailed, err)
		}
	}

	// Perform vector search
	vectorRecords, err := collection.Search(ctx, embeddingResult.DenseVector, topK*2, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRetrievalFailed, err)
	}

	if len(vectorRecords) == 0 {
		return nil, ErrNoResultsFound
	}

	// Convert to retrieval results
	results := make([]RetrievalResult, len(vectorRecords))
	for i, record := range vectorRecords {
		results[i] = RetrievalResult{
			ID:       record.ID,
			URI:     extractURI(record.Metadata),
			Score:   calculateScore(record, embeddingResult.DenseVector),
			Content: extractContent(record.Metadata),
			Level:   extractLevel(record.Metadata),
			Type:    extractType(record.Metadata),
			Metadata: record.Metadata,
		}
	}

	// Sort by score
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	// Apply topK limit
	if len(results) > topK {
		results = results[:topK]
	}

	// Calculate statistics
	stats := RetrievalStats{
		CollectionCount: 1,
		VectorCount:     len(vectorRecords),
		RetrievedCount:  len(results),
		RerankedCount:   len(results),
		LatencyMs:       float64(time.Since(startTime).Milliseconds()),
		ConvergenceRounds: 1,
	}

	return &RetrievalResponse{
		Results:    results,
		Stats:      stats,
		Mode:       r.mode,
		Query:      query,
		TotalCount: len(vectorRecords),
	}, nil
}

// Helper functions

func extractURI(metadata map[string]interface{}) string {
	if uri, ok := metadata["uri"].(string); ok {
		return uri
	}
	return ""
}

func extractContent(metadata map[string]interface{}) string {
	if content, ok := metadata["content"].(string); ok {
		return content
	}
	return ""
}

func extractLevel(metadata map[string]interface{}) int {
	if level, ok := metadata["level"].(float64); ok {
		return int(level)
	}
	if level, ok := metadata["level"].(int); ok {
		return level
	}
	return 0
}

func extractType(metadata map[string]interface{}) string {
	if contextType, ok := metadata["context_type"].(string); ok {
		return contextType
	}
	if contextType, ok := metadata["type"].(string); ok {
		return contextType
	}
	return "resource"
}

func calculateScore(record vectordb.VectorRecord, queryVector vectordb.Vector) float32 {
	// Cosine similarity between record vector and query vector
	if len(record.Vector) != len(queryVector) {
		return 0
	}

	dotProduct := float32(0)
	queryNorm := float32(0)
	recordNorm := float32(0)

	for i := range record.Vector {
		dotProduct += record.Vector[i] * queryVector[i]
		queryNorm += queryVector[i] * queryVector[i]
		recordNorm += record.Vector[i] * record.Vector[i]
	}

	if queryNorm == 0 || recordNorm == 0 {
		return 0
	}

	return dotProduct / (float32(math.Sqrt(float64(queryNorm))) * float32(math.Sqrt(float64(recordNorm))))
}