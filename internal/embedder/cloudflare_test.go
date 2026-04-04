package embedder

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCloudflareEmbedder_Creation(t *testing.T) {
	t.Run("bge-m3 model", func(t *testing.T) {
		embedder, err := NewCloudflareEmbedder("test-key", "test-account", "bge-m3")
		require.NoError(t, err)
		assert.Equal(t, "@cf/baai/bge-m3", embedder.Model())
		assert.Equal(t, "cloudflare", embedder.Provider())
		assert.Equal(t, 1024, embedder.Dimension())
	})

	t.Run("qwen3-embedding-0.6b model", func(t *testing.T) {
		embedder, err := NewCloudflareEmbedder("test-key", "test-account", "qwen3-embedding-0.6b")
		require.NoError(t, err)
		assert.Equal(t, "@cf/qwen/qwen3-embedding-0.6b", embedder.Model())
		assert.Equal(t, "cloudflare", embedder.Provider())
		assert.Equal(t, 1024, embedder.Dimension())
	})

	t.Run("unsupported model", func(t *testing.T) {
		_, err := NewCloudflareEmbedder("test-key", "test-account", "unsupported-model")
		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrUnsupportedModel)
	})
}

func TestCloudflareEmbedder_Validation(t *testing.T) {
	t.Run("empty text", func(t *testing.T) {
		embedder, err := NewCloudflareEmbedder("test-key", "test-account", "bge-m3")
		require.NoError(t, err)

		_, err = embedder.Embed(context.Background(), "", nil)
		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidInput)
	})

	t.Run("empty batch", func(t *testing.T) {
		embedder, err := NewCloudflareEmbedder("test-key", "test-account", "bge-m3")
		require.NoError(t, err)

		_, err = embedder.EmbedBatch(context.Background(), []string{}, nil)
		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidInput)
	})
}

func TestCloudflareEmbedder_Normalization(t *testing.T) {
	testEmbedding := []float32{1.0, 2.0, 3.0, 4.0, 5.0}
	normalized := normalizeEmbedding(testEmbedding)

	// Check that the embedding is normalized (L2 norm should be ~1)
	var norm float32
	for _, v := range normalized {
		norm += v * v
	}
	
	// Allow some floating point tolerance
	assert.InDelta(t, 1.0, float64(norm), 0.001)
}

func TestCloudflareEmbedder_Close(t *testing.T) {
	embedder, err := NewCloudflareEmbedder("test-key", "test-account", "bge-m3")
	require.NoError(t, err)

	err = embedder.Close()
	assert.NoError(t, err)
}

// Integration test - this will only work with valid Cloudflare credentials
// Uncomment and update with real credentials to test actual API calls
/*
func TestCloudflareEmbedder_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Use real Cloudflare credentials from environment or config
	apiKey := "cfat_zHtD5Ca4TP3HdNnsMKHBicHWBp3nO1MHAIktTQZZ65e67164" // davidawarshawsky@gmail.com
	accountID := "311f0db10769a29c0591fc33509391c3" // From credentials.json

	embedder, err := NewCloudflareEmbedder(apiKey, accountID, "bge-m3")
	require.NoError(t, err)

	t.Run("single embedding", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		result, err := embedder.Embed(ctx, "This is a test sentence for embedding", nil)
		if err != nil {
			t.Logf("Embedding failed (expected in test environment): %v", err)
			return
		}

		assert.NotNil(t, result)
		assert.NotEmpty(t, result.DenseVector)
		assert.Equal(t, embedder.Dimension(), len(result.DenseVector))
		assert.Equal(t, "@cf/baai/bge-m3", result.Metadata["model"])
		assert.Equal(t, "cloudflare", result.Metadata["provider"])
	})

	t.Run("batch embedding", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		texts := []string{
			"First test sentence",
			"Second test sentence",
			"Third test sentence",
		}

		results, err := embedder.EmbedBatch(ctx, texts, nil)
		if err != nil {
			t.Logf("Batch embedding failed (expected in test environment): %v", err)
			return
		}

		assert.NotNil(t, results)
		assert.Len(t, results, 3)
		for i, result := range results {
			assert.NotEmpty(t, result.DenseVector)
			assert.Equal(t, embedder.Dimension(), len(result.DenseVector))
			assert.Equal(t, float64(i), result.Metadata["batch_index"])
		}
	})
}
*/
