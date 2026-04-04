package retrieval

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/volcengine/vikingspeed/go/internal/embedder"
	"github.com/volcengine/vikingspeed/go/internal/vectordb"
)

// MockEmbedderWrapper wraps the embedder to implement the EmbedderInterface
type MockEmbedderWrapper struct {
	*embedder.MockEmbedder
}

func (m *MockEmbedderWrapper) Embed(ctx context.Context, text string, options map[string]interface{}) (*vectordb.EmbeddingResult, error) {
	result, err := m.MockEmbedder.Embed(ctx, text, options)
	if err != nil {
		return nil, err
	}
	return &vectordb.EmbeddingResult{
		DenseVector: result.DenseVector,
		Metadata:    result.Metadata,
	}, nil
}

func TestHierarchicalRetriever(t *testing.T) {
	t.Run("Basic retrieval", func(t *testing.T) {
		// Setup
		db := vectordb.NewInMemoryVectorDB()
		defer db.Close()
		
		mockEmbedder := embedder.NewMockEmbedder("test-embedding", "test-provider", 128)
		defer mockEmbedder.Close()
		
		wrapper := &MockEmbedderWrapper{mockEmbedder}
		retriever := NewHierarchicalRetriever(db, wrapper)
		
		// Test retrieval
		response, err := retriever.Retrieve(context.Background(), "test query", 5, nil)
		// It's okay if no results are found for a mock query
		if err != nil && err == ErrNoResultsFound {
			// This is expected for mock embedder with no data
			return
		}
		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, "test query", response.Query)
		assert.Equal(t, ModeThinking, response.Mode)
		assert.NotZero(t, response.Stats.LatencyMs)
	})

	t.Run("Retrieval with actual data", func(t *testing.T) {
		// Setup
		db := vectordb.NewInMemoryVectorDB()
		defer db.Close()
		
		mockEmbedder := embedder.NewMockEmbedder("test-embedding", "test-provider", 3)
		defer mockEmbedder.Close()
		
		wrapper := &MockEmbedderWrapper{mockEmbedder}
		retriever := NewHierarchicalRetriever(db, wrapper)
		
		// Add some test data
		collection, err := db.CreateCollection(context.Background(), "default", 3, nil)
		require.NoError(t, err)
		
		testRecords := []vectordb.VectorRecord{
			{
				ID: "doc1",
				Vector: []float32{0.1, 0.2, 0.3},
				Metadata: map[string]interface{}{
					"uri": "viking://doc1",
					"content": "Hello world",
					"level": 1,
					"context_type": "document",
				},
			},
			{
				ID: "doc2",
				Vector: []float32{0.4, 0.5, 0.6},
				Metadata: map[string]interface{}{
					"uri": "viking://doc2",
					"content": "VikingSpeed is awesome",
					"level": 2,
					"context_type": "document",
				},
			},
		}
		
		require.NoError(t, collection.Insert(context.Background(), testRecords))
		
		// Test retrieval
		response, err := retriever.Retrieve(context.Background(), "test query", 5, nil)
		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.Len(t, response.Results, 2)
		
		// Check that both URIs are present (order may vary)
		uris := make(map[string]bool)
		for _, result := range response.Results {
			uris[result.URI] = true
		}
		assert.True(t, uris["viking://doc1"])
		assert.True(t, uris["viking://doc2"])
		
		// Check scores
		for _, result := range response.Results {
			assert.NotZero(t, result.Score)
		}
	})

	t.Run("Error cases", func(t *testing.T) {
		db := vectordb.NewInMemoryVectorDB()
		defer db.Close()
		
		mockEmbedder := embedder.NewMockEmbedder("test-embedding", "test-provider", 128)
		defer mockEmbedder.Close()
		
		wrapper := &MockEmbedderWrapper{mockEmbedder}
		retriever := NewHierarchicalRetriever(db, wrapper)
		
		// Test empty query
		_, err := retriever.Retrieve(context.Background(), "", 5, nil)
		assert.Error(t, err)
		assert.Equal(t, ErrInvalidQuery, err)
	})

	t.Run("Mode switching", func(t *testing.T) {
		db := vectordb.NewInMemoryVectorDB()
		defer db.Close()
		
		mockEmbedder := embedder.NewMockEmbedder("test-embedding", "test-provider", 128)
		defer mockEmbedder.Close()
		
		wrapper := &MockEmbedderWrapper{mockEmbedder}
		retriever := NewHierarchicalRetriever(db, wrapper)
		
		// Test mode switching
		retriever.SetMode(ModeQuick)
		response, err := retriever.Retrieve(context.Background(), "test query", 5, nil)
		// It's okay if no results are found
		if err != nil && err == ErrNoResultsFound {
			// Expected for mock embedder
		} else {
			require.NoError(t, err)
			assert.Equal(t, ModeQuick, response.Mode)
		}
		
		retriever.SetMode(ModeThinking)
		response, err = retriever.Retrieve(context.Background(), "test query", 5, nil)
		if err != nil && err == ErrNoResultsFound {
			// Expected for mock embedder
		} else {
			require.NoError(t, err)
			assert.Equal(t, ModeThinking, response.Mode)
		}
	})

	t.Run("Score calculation", func(t *testing.T) {
		// Test cosine similarity calculation
		vec1 := vectordb.Vector{1.0, 0.0, 0.0}
		vec2 := vectordb.Vector{1.0, 0.0, 0.0}
		vec3 := vectordb.Vector{0.0, 1.0, 0.0}
		
		record1 := vectordb.VectorRecord{Vector: vec1}
		record2 := vectordb.VectorRecord{Vector: vec2}
		record3 := vectordb.VectorRecord{Vector: vec3}
		
		query := vectordb.Vector{1.0, 0.0, 0.0}
		
		score1 := calculateScore(record1, query)
		score2 := calculateScore(record2, query)
		score3 := calculateScore(record3, query)
		
		assert.Equal(t, float32(1.0), score1)
		assert.Equal(t, float32(1.0), score2)
		assert.Equal(t, float32(0.0), score3)
	})
}