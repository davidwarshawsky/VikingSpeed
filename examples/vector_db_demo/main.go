package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/volcengine/vikingspeed/go/internal/embedder"
	"github.com/volcengine/vikingspeed/go/internal/vectordb"
)

func main() {
	fmt.Println("=== Vector Database Demo ===")
	fmt.Println("This demo shows vector database operations with Cloudflare embeddings")
	
	// Get Cloudflare credentials
	apiKey := os.Getenv("CLOUDFLARE_API_KEY")
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	
	if apiKey == "" || accountID == "" {
		log.Fatal("Please set CLOUDFLARE_API_KEY and CLOUDFLARE_ACCOUNT_ID environment variables")
	}
	
	// Create Cloudflare embedder
	fmt.Println("\n1. Setting up Cloudflare embedder...")
	cloudflareEmbedder, err := embedder.NewCloudflareEmbedder(apiKey, accountID, "bge-m3")
	if err != nil {
		log.Fatalf("Failed to create embedder: %v", err)
	}
	defer cloudflareEmbedder.Close()
	
	// Create vector database
	fmt.Println("\n2. Creating vector database...")
	db := vectordb.NewInMemoryVectorDB()
	
	// Create collection
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	collection, err := db.CreateCollection(ctx, "demo_collection", cloudflareEmbedder.Dimension(), map[string]interface{}{
		"distance_metric": "cosine",
	})
	if err != nil {
		log.Fatalf("Failed to create collection: %v", err)
	}
	
	fmt.Printf("✓ Created collection: %s\n", collection.Name())
	fmt.Printf("  Dimension: %d\n", collection.Dimension())
	
	// Sample documents
	documents := []string{
		"VikingSpeed is an AI platform built with Go and Cloudflare Workers AI",
		"Vector databases enable efficient similarity search for AI applications",
		"Go provides excellent performance for building AI infrastructure",
		"Cloudflare Workers AI offers serverless GPU compute for machine learning",
		"Similarity search is essential for retrieval-augmented generation systems",
	}
	
	fmt.Println("\n3. Embedding and storing documents...")
	
	// Embed and store documents
	for i, doc := range documents {
		fmt.Printf("\n  Document %d: %s\n", i+1, doc)
		
		// Embed the document
		embeddingResult, err := cloudflareEmbedder.Embed(ctx, doc, nil)
		if err != nil {
			log.Printf("  ❌ Embedding failed: %v\n", err)
			continue
		}
		
		// Create vector record
		record := &vectordb.VectorRecord{
			ID:       fmt.Sprintf("doc_%d", i+1),
			Vector:   embeddingResult.DenseVector,
			Metadata: map[string]interface{}{
				"content":   doc,
				"tokens":    embeddingResult.Usage.PromptTokens,
				"neurons":   embeddingResult.Metadata["neurons"],
				"model":     cloudflareEmbedder.Model(),
			},
		}
		
		// Store in vector database
		if err := collection.Insert(ctx, []vectordb.VectorRecord{*record}); err != nil {
			log.Printf("  ❌ Storage failed: %v\n", err)
			continue
		}
		
		fmt.Printf("  ✓ Stored successfully\n")
		fmt.Printf("    ID: %s\n", record.ID)
		fmt.Printf("    Tokens: %d\n", embeddingResult.Usage.PromptTokens)
		fmt.Printf("    Neurons: %.6f\n", embeddingResult.Metadata["neurons"])
	}
	
	fmt.Println("\n4. Testing similarity search...")
	
	// Query the database
	query := "AI platforms with vector search capabilities"
	fmt.Printf("  Query: %s\n", query)
	
	// Embed the query
	queryEmbedding, err := cloudflareEmbedder.Embed(ctx, query, nil)
	if err != nil {
		log.Fatalf("Failed to embed query: %v", err)
	}
	
	// Search for similar documents
	results, err := collection.Search(ctx, queryEmbedding.DenseVector, 3, nil)
	if err != nil {
		log.Fatalf("Failed to search: %v", err)
	}
	
	fmt.Println("  Top 3 results:")
	for i, result := range results {
		if content, ok := result.Metadata["content"].(string); ok {
			fmt.Printf("    %d. [ID: %s] Score: %.6f\n       %s\n",
				i+1, result.ID, result.Score, content)
		}
	}
	
	fmt.Println("\n5. Collection statistics...")
	count, err := collection.Count()
	if err != nil {
		log.Printf("Failed to get count: %v\n", err)
	} else {
		fmt.Printf("  Documents in collection: %d\n", count)
	}
	
	fmt.Println("\n🎉 Vector database demo completed successfully!")
	fmt.Println("   The system is ready for production use with Cloudflare Workers AI.")
}
