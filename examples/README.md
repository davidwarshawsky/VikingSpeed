# VikingSpeed Examples

This directory contains ready-to-run examples demonstrating VikingSpeed's capabilities with Cloudflare Workers AI integration.

## 📁 Available Examples

### 1. Cloudflare Workers AI Demo
**Location**: `examples/cloudflare_demo/`

**Description**: Demonstrates Cloudflare Workers AI embedding services with both individual and batch processing.

**Features**:
- Individual text embedding
- Batch embedding
- Performance metrics
- Free tier usage analysis

**Run**:
```bash
cd examples/cloudflare_demo
export CLOUDFLARE_API_KEY="your-key"
export CLOUDFLARE_ACCOUNT_ID="your-account-id"
go run main.go
```

### 2. Vector Database Demo
**Location**: `examples/vector_db_demo/`

**Description**: Shows complete vector database operations with Cloudflare embeddings.

**Features**:
- Vector database creation
- Document embedding and storage
- Similarity search
- Collection statistics

**Run**:
```bash
cd examples/vector_db_demo
export CLOUDFLARE_API_KEY="your-key"
export CLOUDFLARE_ACCOUNT_ID="your-account-id"
go run main.go
```

### 3. Retrieval System Demo
**Location**: `examples/retrieval_demo/`

**Description**: Demonstrates the hierarchical retrieval system with Cloudflare embeddings.

**Features**:
- Knowledge base construction
- Retrieval-augmented generation workflow
- Similarity scoring
- Performance metrics

**Run**:
```bash
cd examples/retrieval_demo
export CLOUDFLARE_API_KEY="your-key"
export CLOUDFLARE_ACCOUNT_ID="your-account-id"
go run main.go
```

## 🚀 Prerequisites

All examples require:
- Go 1.22+
- Cloudflare Workers AI account
- Environment variables set:
  ```bash
  export CLOUDFLARE_API_KEY="your-api-key"
  export CLOUDFLARE_ACCOUNT_ID="your-account-id"
  ```

## 📊 Expected Output

Each example provides:
- Step-by-step execution logs
- Performance metrics (timing, tokens, neurons)
- Success/failure indicators
- Usage statistics

## 🔧 Customization

Examples can be easily modified:
- Change embedding models (bge-m3, qwen3-embedding-0.6b)
- Adjust batch sizes
- Modify similarity search parameters
- Add custom metadata

## 📈 Performance Notes

- **Embedding speed**: ~180-380ms per request
- **Batch efficiency**: ~48% faster than individual calls
- **Vector search**: O(log n) complexity
- **Free tier**: ~9,300 requests/day capacity

## 🎯 Use Cases

These examples demonstrate real-world applications:
- AI-powered search engines
- Content recommendation systems
- Semantic analysis tools
- Knowledge base systems
- Retrieval-augmented generation

---

**Note**: All examples use the Cloudflare Workers AI free tier and consume minimal neurons (~0.5 neurons per run).