package embedder

import (
	"context"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockEmbedder(t *testing.T) {
	t.Run("Basic embedding", func(t *testing.T) {
		embedder := NewMockEmbedder("test-model", "test-provider", 128)
		defer embedder.Close()

		result, err := embedder.Embed(context.Background(), "Hello, world!", nil)
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.True(t, result.IsDense())
		assert.False(t, result.IsSparse())
		assert.Len(t, result.DenseVector, 128)
		assert.NotNil(t, result.Usage)
		assert.Equal(t, "test-model", embedder.Model())
		assert.Equal(t, "test-provider", embedder.Provider())
		assert.Equal(t, 128, embedder.Dimension())
	})

	t.Run("Deterministic output", func(t *testing.T) {
		embedder := NewMockEmbedder("test-model", "test-provider", 10)
		defer embedder.Close()

		// Same input should produce same output
		result1, err1 := embedder.Embed(context.Background(), "test", nil)
		result2, err2 := embedder.Embed(context.Background(), "test", nil)

		require.NoError(t, err1)
		require.NoError(t, err2)
		assert.Equal(t, result1.DenseVector, result2.DenseVector)
	})

	t.Run("Error cases", func(t *testing.T) {
		embedder := NewMockEmbedder("test-model", "test-provider", 128)

		// Test empty input
		_, err := embedder.Embed(context.Background(), "", nil)
		assert.Error(t, err)
		assert.Equal(t, ErrInvalidInput, err)

		// Test closed embedder
		embedder.Close()
		_, err = embedder.Embed(context.Background(), "test", nil)
		assert.Error(t, err)
	})

	t.Run("TruncateAndNormalize", func(t *testing.T) {
		// Test with dimension that requires truncation and normalization
		embedding := []float32{1.0, 2.0, 3.0, 4.0, 5.0}
		dim := 3
		result := TruncateAndNormalize(embedding, &dim)
		
		assert.Len(t, result, 3)
		// Should be truncated to [1,2,3] and normalized
		expectedNorm := float32(math.Sqrt(1*1 + 2*2 + 3*3))
		expected := []float32{1.0/expectedNorm, 2.0/expectedNorm, 3.0/expectedNorm}
		assert.InDeltaSlice(t, expected, result, 0.0001)
		
		// Test with no truncation needed
		embedding2 := []float32{1.0, 2.0}
		dim2 := 5
		result2 := TruncateAndNormalize(embedding2, &dim2)
		assert.Equal(t, embedding2, result2)
		
		// Test normalization (only happens when truncation occurs)
		embedding3 := []float32{3.0, 0.0, 1.0}
		dim3 := 2
		result3 := TruncateAndNormalize(embedding3, &dim3)
		// Should be truncated to [3,0] and then normalized to [1,0]
		assert.InDeltaSlice(t, []float32{1.0, 0.0}, result3, 0.0001)
	})
}