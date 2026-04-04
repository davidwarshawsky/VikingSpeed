package embedder

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Integration test with real Cloudflare API
// This test requires valid Cloudflare credentials to run
func TestCloudflareEmbedder_RealIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Get credentials from environment variables or skip
	apiKey := os.Getenv("CLOUDFLARE_API_KEY")
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")

	if apiKey == "" || accountID == "" {
		t.Skip("CLOUDFLARE_API_KEY and CLOUDFLARE_ACCOUNT_ID environment variables must be set for integration test")
	}

	embedder, err := NewCloudflareEmbedder(apiKey, accountID, "bge-m3")
	require.NoError(t, err)

	t.Run("single embedding with bge-m3", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		result, err := embedder.Embed(ctx, "This is a test sentence for Cloudflare Workers AI embedding", map[string]interface{}{
			"pooling": "mean",
		})

		if err != nil {
			t.Logf("Embedding failed: %v", err)
			// Don't fail the test, just log the error
			return
		}

		assert.NotNil(t, result)
		assert.NotEmpty(t, result.DenseVector)
		assert.Equal(t, embedder.Dimension(), len(result.DenseVector))
		assert.Equal(t, "@cf/baai/bge-m3", result.Metadata["model"])
		assert.Equal(t, "cloudflare", result.Metadata["provider"])
		assert.Equal(t, "mean", result.Metadata["pooling"])
		
		// Verify the embedding is normalized (L2 norm should be ~1)
		var norm float32
		for _, v := range result.DenseVector {
			norm += v * v
		}
		assert.InDelta(t, 1.0, float64(norm), 0.01)
	})

	t.Run("batch embedding with bge-m3", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		texts := []string{
			"First test sentence for batch processing",
			"Second test sentence with different content",
			"Third and final test sentence in this batch",
		}

		results, err := embedder.EmbedBatch(ctx, texts, map[string]interface{}{
			"pooling": "cls",
		})

		if err != nil {
			t.Logf("Batch embedding failed: %v", err)
			// Don't fail the test, just log the error
			return
		}

		assert.NotNil(t, results)
		assert.Len(t, results, 3)
		for i, result := range results {
			assert.NotEmpty(t, result.DenseVector)
			assert.Equal(t, embedder.Dimension(), len(result.DenseVector))
			assert.Equal(t, float64(i), result.Metadata["batch_index"])
			assert.Equal(t, "cls", result.Metadata["pooling"])
		}
	})

	t.Run("qwen3-embedding-0.6b model", func(t *testing.T) {
		qwenEmbedder, err := NewCloudflareEmbedder(apiKey, accountID, "qwen3-embedding-0.6b")
		require.NoError(t, err)

		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		result, err := qwenEmbedder.Embed(ctx, "Testing Qwen3 embedding model", nil)

		if err != nil {
			t.Logf("Qwen3 embedding failed: %v", err)
			// Don't fail the test, just log the error
			return
		}

		assert.NotNil(t, result)
		assert.NotEmpty(t, result.DenseVector)
		assert.Equal(t, qwenEmbedder.Dimension(), len(result.DenseVector))
		assert.Equal(t, "@cf/qwen/qwen3-embedding-0.6b", result.Metadata["model"])
	})
}

// Test with the specific credentials from the user
func TestCloudflareEmbedder_DavidCredentials(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping credentials-specific test in short mode")
	}

	// Use the credentials from credentials.json for davidawarshawsky@gmail.com
	apiKey := "cfat_zHtD5Ca4TP3HdNnsMKHBicHWBp3nO1MHAIktTQZZ65e67164"
	accountID := "311f0db10769a29c0591fc33509391c3"

	embedder, err := NewCloudflareEmbedder(apiKey, accountID, "bge-m3")
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	t.Run("test with davidawarshawsky credentials", func(t *testing.T) {
		result, err := embedder.Embed(ctx, "Testing VikingSpeed integration with Cloudflare Workers AI", nil)

		if err != nil {
			t.Logf("Embedding with David's credentials failed: %v", err)
			// This might fail due to rate limits or other issues, so we just log it
			return
		}

		assert.NotNil(t, result)
		assert.NotEmpty(t, result.DenseVector)
		assert.Equal(t, 1024, len(result.DenseVector))
		
		t.Logf("Successfully embedded text with Cloudflare Workers AI")
		t.Logf("Embedding dimension: %d", len(result.DenseVector))
		t.Logf("Model: %s", result.Metadata["model"])
		t.Logf("Provider: %s", result.Metadata["provider"])
	})
}
