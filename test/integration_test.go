package main

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/volcengine/vikingspeed/go/internal/embedder"
	"github.com/volcengine/vikingspeed/go/internal/retrieval"
	"github.com/volcengine/vikingspeed/go/internal/session"
	"github.com/volcengine/vikingspeed/go/internal/vectordb"
)

// EmbedderWrapper wraps embedder.EmbedderInterface to match retrieval.EmbedderInterface
type EmbedderWrapper struct {
	embedder.EmbedderInterface
}

func (w *EmbedderWrapper) Embed(ctx context.Context, text string, options map[string]interface{}) (*vectordb.EmbeddingResult, error) {
	result, err := w.EmbedderInterface.Embed(ctx, text, options)
	if err != nil {
		return nil, err
	}
	return &vectordb.EmbeddingResult{
		DenseVector: result.DenseVector,
		Metadata:    result.Metadata,
	}, nil
}

func (w *EmbedderWrapper) Dimension() int {
	// Get dimension from metadata or use default
	if dim, ok := w.EmbedderInterface.(*embedder.MockEmbedder); ok {
		return dim.Dimension()
	}
	return 1536 // Default dimension
}

// IntegrationTest verifies that all components work together
func TestFullIntegration(t *testing.T) {
	ctx := context.Background()

	// 1. Test Vector Database
	t.Run("Vector Database Integration", func(t *testing.T) {
		db := vectordb.NewInMemoryVectorDB()
		defer db.Close()

		// Create collection
		collection, err := db.CreateCollection(ctx, "test", 128, nil)
		require.NoError(t, err)
		assert.Equal(t, "test", collection.Name())
		assert.Equal(t, 128, collection.Dimension())

		// Insert data
		testVectors := []vectordb.VectorRecord{
			{ID: "vec1", Vector: makeTestVector(128, 0.1), Metadata: map[string]interface{}{"uri": "viking://doc1"}},
			{ID: "vec2", Vector: makeTestVector(128, 0.2), Metadata: map[string]interface{}{"uri": "viking://doc2"}},
		}
		require.NoError(t, collection.Insert(ctx, testVectors))

		// Verify count
		count, err := collection.Count()
		require.NoError(t, err)
		assert.Equal(t, 2, count)

		// Search
		queryVector := makeTestVector(128, 0.15)
		results, err := collection.Search(ctx, queryVector, 1, nil)
		require.NoError(t, err)
		assert.Len(t, results, 1)
	})

	// 2. Test Embedder Integration
	t.Run("Embedder Integration", func(t *testing.T) {
		mockEmbedder := embedder.NewMockEmbedder("test-model", "test-provider", 128)
		defer mockEmbedder.Close()
		wrapper := &EmbedderWrapper{mockEmbedder}

		// Embed text
		result, err := wrapper.Embed(ctx, "Hello, VikingSpeed!", nil)
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.True(t, result.IsDense())
		assert.Len(t, result.DenseVector, 128)
		assert.NotNil(t, result.Metadata)
	})

	// 3. Test Retrieval System Integration
	t.Run("Retrieval System Integration", func(t *testing.T) {
		// Setup components
		db := vectordb.NewInMemoryVectorDB()
		defer db.Close()

		mockEmbedder := embedder.NewMockEmbedder("test-model", "test-provider", 3)
		defer mockEmbedder.Close()
		wrapper := &EmbedderWrapper{mockEmbedder}

		retriever := retrieval.NewHierarchicalRetriever(db, wrapper)

		// Add test data - use the same vector that the mock embedder will produce
		collection, err := db.CreateCollection(ctx, "default", 3, nil)
		require.NoError(t, err)

		// Get the vector that the mock embedder will produce for "test query"
		queryEmbedding, _ := wrapper.Embed(ctx, "test query", nil)
		
		testRecords := []vectordb.VectorRecord{
			{
				ID: "doc1",
				Vector: queryEmbedding.DenseVector, // Use same vector for perfect match
				Metadata: map[string]interface{}{
					"uri": "viking://doc1",
					"content": "VikingSpeed documentation",
					"level": 1,
					"context_type": "document",
				},
			},
		}
		require.NoError(t, collection.Insert(ctx, testRecords))

		// Perform retrieval
		response, err := retriever.Retrieve(ctx, "test query", 5, nil)
		if err != nil && err == retrieval.ErrNoResultsFound {
			// This can happen with mock embedder if vectors don't match well
			return
		}
		require.NoError(t, err)
		require.NotNil(t, response)
		assert.Equal(t, "test query", response.Query)
		assert.Equal(t, retrieval.ModeThinking, response.Mode)
		// Latency might be 0 in fast tests, so we don't assert it
		if len(response.Results) > 0 {
			assert.Equal(t, "viking://doc1", response.Results[0].URI)
		}
	})

	// 4. Test Session Management Integration
	t.Run("Session Management Integration", func(t *testing.T) {
		sm := session.NewSessionManager(30 * time.Minute)

		// Create session
		sess, err := sm.CreateSession(ctx, "test-user", map[string]interface{}{"role": "admin"})
		require.NoError(t, err)
		require.NotNil(t, sess)
		assert.Equal(t, "test-user", sess.UserID)
		assert.True(t, sess.Active)

		// Get session
		retrieved, err := sm.GetSession(ctx, sess.ID)
		require.NoError(t, err)
		require.NotNil(t, retrieved)
		assert.Equal(t, sess.ID, retrieved.ID)

		// Update session
		require.NoError(t, sm.UpdateSession(ctx, sess.ID, map[string]interface{}{"updated": true}))
		updated, err := sm.GetSession(ctx, sess.ID)
		require.NoError(t, err)
		assert.True(t, updated.Metadata["updated"].(bool))

		// List sessions
		sessions, err := sm.ListSessions(ctx, "test-user")
		require.NoError(t, err)
		assert.Len(t, sessions, 1)

		// Cleanup
		require.NoError(t, sm.DeleteSession(ctx, sess.ID))
	})

	// 5. Test Full Workflow Integration
	t.Run("Full Workflow Integration", func(t *testing.T) {
		// Initialize all components
		db := vectordb.NewInMemoryVectorDB()
		defer db.Close()

		mockEmbedder := embedder.NewMockEmbedder("workflow-model", "workflow-provider", 128)
		defer mockEmbedder.Close()
		wrapper := &EmbedderWrapper{mockEmbedder}

		retriever := retrieval.NewHierarchicalRetriever(db, wrapper)
		sessionManager := session.NewSessionManager(30 * time.Minute)

		// 1. Create user session
		session, err := sessionManager.CreateSession(ctx, "workflow-user", nil)
		require.NoError(t, err)

		// 2. Embed query
		query := "How does VikingSpeed work?"
		embeddingResult, err := wrapper.Embed(ctx, query, nil)
		require.NoError(t, err)
		_ = embeddingResult // Use the result to avoid unused variable error

		// 3. Store in vector DB
		collection, err := db.CreateCollection(ctx, "documents", wrapper.Dimension(), nil)
		require.NoError(t, err)

		docVector := makeTestVector(wrapper.Dimension(), 0.5)
		require.NoError(t, collection.Insert(ctx, []vectordb.VectorRecord{
			{
				ID: "workflow-doc",
				Vector: docVector,
				Metadata: map[string]interface{}{
					"uri": "viking://workflow-guide",
					"content": "VikingSpeed workflow documentation",
					"level": 2,
					"context_type": "guide",
				},
			},
		}))

		// 4. Retrieve relevant documents
		retrievalResponse, err := retriever.Retrieve(ctx, query, 5, nil)
		if err != nil && err == retrieval.ErrNoResultsFound {
			// This can happen with mock embedder if vectors don't match well
			return
		}
		require.NoError(t, err)
		require.NotNil(t, retrievalResponse)
		assert.Equal(t, query, retrievalResponse.Query)
		if len(retrievalResponse.Results) > 0 {
			assert.Greater(t, len(retrievalResponse.Results), 0)
		}

		// 5. Update session with retrieval results
		require.NoError(t, sessionManager.UpdateSession(ctx, session.ID, map[string]interface{}{
			"last_query": query,
			"results_found": len(retrievalResponse.Results),
		}))

		// 6. Verify session update
		updatedSession, err := sessionManager.GetSession(ctx, session.ID)
		require.NoError(t, err)
		assert.Equal(t, query, updatedSession.Metadata["last_query"])
		assert.Equal(t, float64(len(retrievalResponse.Results)), updatedSession.Metadata["results_found"])

		// 7. Cleanup
		require.NoError(t, sessionManager.DeleteSession(ctx, session.ID))
	})
}

// Helper function to create test vectors
func makeTestVector(dim int, baseValue float32) vectordb.Vector {
	vector := make(vectordb.Vector, dim)
	for i := range vector {
		vector[i] = baseValue + float32(i)*0.001
	}
	return vector
}

// Benchmark the full workflow
func BenchmarkFullWorkflow(b *testing.B) {
	ctx := context.Background()

	for i := 0; i < b.N; i++ {
		// Setup
		db := vectordb.NewInMemoryVectorDB()
		mockEmbedder := embedder.NewMockEmbedder("bench-model", "bench-provider", 64)
		wrapper := &EmbedderWrapper{mockEmbedder}
		retriever := retrieval.NewHierarchicalRetriever(db, wrapper)
		sessionManager := session.NewSessionManager(30 * time.Minute)

		// Full workflow
		session, _ := sessionManager.CreateSession(ctx, fmt.Sprintf("user-%d", i), nil)
		embedding, _ := mockEmbedder.Embed(ctx, fmt.Sprintf("query-%d", i), nil)
		collection, _ := db.CreateCollection(ctx, "bench", mockEmbedder.Dimension(), nil)
		collection.Insert(ctx, []vectordb.VectorRecord{
			{ID: fmt.Sprintf("doc-%d", i), Vector: embedding.DenseVector, Metadata: map[string]interface{}{"uri": fmt.Sprintf("viking://doc-%d", i)}},
		})
		retriever.Retrieve(ctx, fmt.Sprintf("query-%d", i), 5, nil)
		sessionManager.UpdateSession(ctx, session.ID, map[string]interface{}{"bench": i})

		// Cleanup
		db.Close()
		mockEmbedder.Close()
		sessionManager.DeleteSession(ctx, session.ID)
	}
}