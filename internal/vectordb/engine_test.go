package vectordb

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInMemoryVectorDB(t *testing.T) {
	t.Run("Create and manage collections", func(t *testing.T) {
		db := NewInMemoryVectorDB()
		defer db.Close()

		// Test create collection
		coll, err := db.CreateCollection(context.Background(), "test", 128, nil)
		require.NoError(t, err)
		require.NotNil(t, coll)
		assert.Equal(t, "test", coll.Name())
		assert.Equal(t, 128, coll.Dimension())

		// Test get collection
		retrieved, err := db.GetCollection(context.Background(), "test")
		require.NoError(t, err)
		assert.Equal(t, coll, retrieved)

		// Test list collections
		collections, err := db.ListCollections(context.Background())
		require.NoError(t, err)
		assert.Contains(t, collections, "test")

		// Test delete collection
		require.NoError(t, db.DeleteCollection(context.Background(), "test"))
		_, err = db.GetCollection(context.Background(), "test")
		assert.Error(t, err)
	})

	t.Run("Collection operations", func(t *testing.T) {
		db := NewInMemoryVectorDB()
		defer db.Close()

		coll, err := db.CreateCollection(context.Background(), "test", 3, nil)
		require.NoError(t, err)

		// Test insert
		records := []VectorRecord{
			{ID: "rec1", Vector: Vector{0.1, 0.2, 0.3}, Metadata: map[string]interface{}{"type": "test"}},
			{ID: "rec2", Vector: Vector{0.4, 0.5, 0.6}, Metadata: map[string]interface{}{"type": "test"}},
		}
		require.NoError(t, coll.Insert(context.Background(), records))

		// Test count
		count, err := coll.Count()
		require.NoError(t, err)
		assert.Equal(t, 2, count)

		// Test fetch
		fetched, err := coll.Fetch(context.Background(), []string{"rec1", "rec2"})
		require.NoError(t, err)
		assert.Len(t, fetched, 2)

		// Test search
		query := Vector{0.1, 0.2, 0.3}
		results, err := coll.Search(context.Background(), query, 1, nil)
		require.NoError(t, err)
		assert.Len(t, results, 1)

		// Test delete
		require.NoError(t, coll.Delete(context.Background(), []string{"rec1"}))
		count, err = coll.Count()
		require.NoError(t, err)
		assert.Equal(t, 1, count)
	})

	t.Run("Error cases", func(t *testing.T) {
		db := NewInMemoryVectorDB()
		defer db.Close()

		// Test dimension mismatch
		coll, err := db.CreateCollection(context.Background(), "test", 3, nil)
		require.NoError(t, err)

		wrongDimRecords := []VectorRecord{
			{ID: "rec1", Vector: Vector{0.1, 0.2}, Metadata: map[string]interface{}{}}, // Wrong dimension
		}
		assert.Error(t, coll.Insert(context.Background(), wrongDimRecords))

		// Test get non-existent collection
		_, err = db.GetCollection(context.Background(), "nonexistent")
		assert.Error(t, err)
	})
}