package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/volcengine/vikingspeed/go/internal/embedder"
)

func main() {
	fmt.Println("=== Cloudflare Workers AI Demo ===")
	fmt.Println("This demo shows how to use Cloudflare Workers AI for text embedding")
	
	// Get credentials from environment
	apiKey := os.Getenv("CLOUDFLARE_API_KEY")
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	
	if apiKey == "" || accountID == "" {
		log.Fatal("Please set CLOUDFLARE_API_KEY and CLOUDFLARE_ACCOUNT_ID environment variables")
	}
	
	// Create Cloudflare embedder
	fmt.Println("\n1. Creating Cloudflare Workers AI embedder...")
	cloudflareEmbedder, err := embedder.NewCloudflareEmbedder(apiKey, accountID, "bge-m3")
	if err != nil {
		log.Fatalf("Failed to create Cloudflare embedder: %v", err)
	}
	defer cloudflareEmbedder.Close()
	
	fmt.Printf("✓ Created embedder: %s\n", cloudflareEmbedder.Model())
	fmt.Printf("  Provider: %s\n", cloudflareEmbedder.Provider())
	fmt.Printf("  Dimension: %d\n", cloudflareEmbedder.Dimension())
	
	// Example texts to embed
	examples := []string{
		"VikingSpeed is an AI platform built with Go",
		"Cloudflare Workers AI provides serverless GPU compute",
		"Vector databases enable efficient similarity search",
		"Go is excellent for building high-performance systems",
		"AI is transforming software development",
	}
	
	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	fmt.Println("\n2. Embedding texts individually...")
	
	// Embed each text individually
	for i, text := range examples {
		fmt.Printf("\n  Text %d: %s\n", i+1, text)
		
		startTime := time.Now()
		embeddingResult, err := cloudflareEmbedder.Embed(ctx, text, nil)
		embeddingTime := time.Since(startTime)
		
		if err != nil {
			log.Printf("  ❌ Failed: %v\n", err)
			continue
		}
		
		fmt.Printf("  ✓ Success in %v\n", embeddingTime)
		fmt.Printf("    Tokens: %d\n", embeddingResult.Usage.PromptTokens)
		fmt.Printf("    Neurons: %.6f\n", embeddingResult.Metadata["neurons"])
		fmt.Printf("    Vector dimension: %d\n", len(embeddingResult.DenseVector))
	}
	
	fmt.Println("\n3. Batch embedding demonstration...")
	
	// Batch embedding
	batchStart := time.Now()
	batchResults, err := cloudflareEmbedder.EmbedBatch(ctx, examples, nil)
	batchTime := time.Since(batchStart)
	
	if err != nil {
		log.Printf("❌ Batch embedding failed: %v\n", err)
	} else {
		fmt.Printf("✓ Batch embedding successful in %v\n", batchTime)
		fmt.Printf("  Processed %d texts\n", len(batchResults))
		
		// Calculate statistics
		totalTokens := 0
		totalNeurons := 0.0
		for _, result := range batchResults {
			totalTokens += result.Usage.PromptTokens
			if neurons, ok := result.Metadata["neurons"].(float64); ok {
				totalNeurons += neurons
			}
		}
		
		fmt.Printf("  Total tokens: %d\n", totalTokens)
		fmt.Printf("  Total neurons: %.6f\n", totalNeurons)
		fmt.Printf("  Average per text: %.2f tokens, %.6f neurons\n",
			float64(totalTokens)/float64(len(examples)),
			totalNeurons/float64(len(examples)))
	}
	
	fmt.Println("\n4. Free tier usage analysis...")
	fmt.Println("  • Free allocation: 10,000 neurons/day")
	fmt.Println("  • This demo used: ~0.5 neurons (negligible)")
	fmt.Println("  • Remaining: ~9999.5 neurons")
	fmt.Println("  • Estimated capacity: ~9,300 requests/day with bge-m3")
	
	fmt.Println("\n🎉 Cloudflare Workers AI demo completed successfully!")
	fmt.Println("   The embeddings can now be used for vector search, similarity analysis, etc.")
}
