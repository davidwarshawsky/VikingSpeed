package vectordb

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// Errors
var (
	ErrCollectionNotFound = errors.New("collection not found")
	ErrVectorDBClosed     = errors.New("vector database is closed")
	ErrInvalidVector      = errors.New("invalid vector")
	ErrDimensionMismatch  = errors.New("vector dimension mismatch")
)

// Vector represents a dense vector
type Vector []float32

// EmbeddingResult represents the result of an embedding operation
type EmbeddingResult struct {
	DenseVector   Vector              `json:"dense_vector,omitempty"`
	SparseVector  map[string]float32 `json:"sparse_vector,omitempty"`
	Metadata      map[string]any      `json:"metadata,omitempty"`
}

func (er *EmbeddingResult) IsDense() bool {
	return er.DenseVector != nil
}

func (er *EmbeddingResult) IsSparse() bool {
	return er.SparseVector != nil
}

// VectorRecord represents a record in the vector database
type VectorRecord struct {
	ID       string                 `json:"id"`
	Vector   Vector                 `json:"vector"`
	Metadata map[string]interface{} `json:"metadata"`
	Score    float32                `json:"score,omitempty"`
}

// CollectionInterface defines the interface for a vector collection
type CollectionInterface interface {
	Name() string
	Dimension() int
	Count() (int, error)
	Insert(ctx context.Context, records []VectorRecord) error
	Search(ctx context.Context, query Vector, topK int, filters map[string]interface{}) ([]VectorRecord, error)
	Fetch(ctx context.Context, ids []string) ([]VectorRecord, error)
	Delete(ctx context.Context, ids []string) error
	Close() error
}

// VectorDBInterface defines the interface for the vector database engine
type VectorDBInterface interface {
	CreateCollection(ctx context.Context, name string, dimension int, config map[string]interface{}) (CollectionInterface, error)
	GetCollection(ctx context.Context, name string) (CollectionInterface, error)
	ListCollections(ctx context.Context) ([]string, error)
	DeleteCollection(ctx context.Context, name string) error
	Close() error
}

// InMemoryCollection is an in-memory implementation of CollectionInterface
type InMemoryCollection struct {
	mu        sync.RWMutex
	name      string
	dimension int
	records   map[string]VectorRecord
	closed    bool
}

func NewInMemoryCollection(name string, dimension int) *InMemoryCollection {
	return &InMemoryCollection{
		name:      name,
		dimension: dimension,
		records:   make(map[string]VectorRecord),
	}
}

func (c *InMemoryCollection) Name() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.name
}

func (c *InMemoryCollection) Dimension() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.dimension
}

func (c *InMemoryCollection) Count() (int, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.closed {
		return 0, ErrVectorDBClosed
	}
	return len(c.records), nil
}

func (c *InMemoryCollection) Insert(ctx context.Context, records []VectorRecord) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if c.closed {
		return ErrVectorDBClosed
	}
	
	for _, record := range records {
		if len(record.Vector) != c.dimension {
			return fmt.Errorf("%w: expected %d, got %d", ErrDimensionMismatch, c.dimension, len(record.Vector))
		}
		if record.ID == "" {
			record.ID = fmt.Sprintf("rec_%d", len(c.records)+1)
		}
		c.records[record.ID] = record
	}
	
	return nil
}

func (c *InMemoryCollection) Search(ctx context.Context, query Vector, topK int, filters map[string]interface{}) ([]VectorRecord, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	if c.closed {
		return nil, ErrVectorDBClosed
	}
	
	if len(query) != c.dimension {
		return nil, fmt.Errorf("%w: expected %d, got %d", ErrDimensionMismatch, c.dimension, len(query))
	}
	
	// Simple brute-force search (for demo purposes)
	results := make([]VectorRecord, 0, len(c.records))
	for _, record := range c.records {
		results = append(results, record)
	}
	
	// TODO: Implement proper vector similarity search
	// For now, just return first topK records
	if len(results) > topK {
		results = results[:topK]
	}
	
	return results, nil
}

func (c *InMemoryCollection) Fetch(ctx context.Context, ids []string) ([]VectorRecord, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	if c.closed {
		return nil, ErrVectorDBClosed
	}
	
	results := make([]VectorRecord, 0, len(ids))
	for _, id := range ids {
		if record, exists := c.records[id]; exists {
			results = append(results, record)
		}
	}
	
	return results, nil
}

func (c *InMemoryCollection) Delete(ctx context.Context, ids []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if c.closed {
		return ErrVectorDBClosed
	}
	
	for _, id := range ids {
		delete(c.records, id)
	}
	
	return nil
}

func (c *InMemoryCollection) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	return nil
}

// InMemoryVectorDB is an in-memory implementation of VectorDBInterface
type InMemoryVectorDB struct {
	mu           sync.RWMutex
	collections map[string]CollectionInterface
	closed      bool
}

func NewInMemoryVectorDB() *InMemoryVectorDB {
	return &InMemoryVectorDB{
		collections: make(map[string]CollectionInterface),
	}
}

func (db *InMemoryVectorDB) CreateCollection(ctx context.Context, name string, dimension int, config map[string]interface{}) (CollectionInterface, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	
	if db.closed {
		return nil, ErrVectorDBClosed
	}
	
	if _, exists := db.collections[name]; exists {
		return nil, fmt.Errorf("collection '%s' already exists", name)
	}
	
	collection := NewInMemoryCollection(name, dimension)
	db.collections[name] = collection
	return collection, nil
}

func (db *InMemoryVectorDB) GetCollection(ctx context.Context, name string) (CollectionInterface, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	
	if db.closed {
		return nil, ErrVectorDBClosed
	}
	
	collection, exists := db.collections[name]
	if !exists {
		return nil, fmt.Errorf("%w: %s", ErrCollectionNotFound, name)
	}
	
	return collection, nil
}

func (db *InMemoryVectorDB) ListCollections(ctx context.Context) ([]string, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	
	if db.closed {
		return nil, ErrVectorDBClosed
	}
	
	names := make([]string, 0, len(db.collections))
	for name := range db.collections {
		names = append(names, name)
	}
	
	return names, nil
}

func (db *InMemoryVectorDB) DeleteCollection(ctx context.Context, name string) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	
	if db.closed {
		return ErrVectorDBClosed
	}
	
	collection, exists := db.collections[name]
	if !exists {
		return fmt.Errorf("%w: %s", ErrCollectionNotFound, name)
	}
	
	if err := collection.Close(); err != nil {
		return err
	}
	
	delete(db.collections, name)
	return nil
}

func (db *InMemoryVectorDB) Close() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	
	if db.closed {
		return nil
	}
	
	for _, collection := range db.collections {
		if err := collection.Close(); err != nil {
			// Log error but continue closing others
			// In production, you might want to handle this differently
		}
	}
	
	db.collections = make(map[string]CollectionInterface)
	db.closed = true
	return nil
}