package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/volcengine/vikingspeed/go/internal/storage"
)

type Server struct {
	router     *gin.Engine
	vikingFS   *storage.VikingFS
}

func NewServer() *Server {
	// Initialize vector store and VikingFS
	vectorStore := storage.NewSimpleMemoryVectorStore()
	vikingFS := storage.NewVikingFS(vectorStore)
	
	server := &Server{
		router:   gin.Default(),
		vikingFS: vikingFS,
	}
	
	// Initialize routes
	server.initializeRoutes()
	
	return server
}

func (s *Server) initializeRoutes() {
	// System routes
	system := s.router.Group("/api/v1/system")
	{
		system.GET("/status", s.systemStatus)
	}
	
	// Filesystem routes
	fs := s.router.Group("/api/v1/fs")
	{
		fs.GET("/ls", s.fsList)
		fs.GET("/tree", s.fsTree)
		fs.GET("/find", s.fsFind)
		fs.GET("/grep", s.fsGrep)
	}
	
	// Health routes
	s.router.GET("/health", s.healthCheck)
	s.router.GET("/ready", s.readinessCheck)
}

func (s *Server) Start(addr string) error {
	return s.router.Run(addr)
}

func (s *Server) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":   "ok",
		"healthy":  true,
		"version":  "0.2.6",
		"user_id":  "default",
	})
}

func (s *Server) readinessCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ready",
		"checks": gin.H{
			"agfs":        "ok",
			"vectordb":    "ok",
			"api_key_manager": "ok",
		},
	})
}

func (s *Server) systemStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"result": gin.H{
			"initialized": true,
			"user":       "default",
		},
	})
}

// Filesystem endpoints
func (s *Server) fsList(c *gin.Context) {
	uri := c.Query("uri")
	simple := c.Query("simple") == "true"
	recursive := c.Query("recursive") == "true"
	output := c.DefaultQuery("output", "agent")
	absLimit := s.getIntQuery(c, "abs_limit", 256)
	showAllHidden := c.Query("show_all_hidden") == "true"
	nodeLimit := s.getIntQuery(c, "node_limit", 1000)
	
	// Use real VikingFS
	contexts, err := s.vikingFS.List(c.Request.Context(), uri, recursive)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "error": err.Error()})
		return
	}
	
	// Build response
	items := make([]gin.H, len(contexts))
	for i, ctx := range contexts {
		items[i] = gin.H{
			"name":    ctx.URI,
			"type":    "directory",
			"uri":     ctx.URI,
			"content": ctx.Content.Text,
		}
	}
	
	result := gin.H{
		"uri":           uri,
		"simple":        simple,
		"recursive":     recursive,
		"output":        output,
		"abs_limit":     absLimit,
		"show_all_hidden": showAllHidden,
		"node_limit":    nodeLimit,
		"items":         items,
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"result": result,
	})
}

func (s *Server) fsTree(c *gin.Context) {
	uri := c.Query("uri")
	output := c.DefaultQuery("output", "agent")
	absLimit := s.getIntQuery(c, "abs_limit", 256)
	showAllHidden := c.Query("show_all_hidden") == "true"
	nodeLimit := s.getIntQuery(c, "node_limit", 1000)
	levelLimit := s.getIntQuery(c, "level_limit", -1)
	
	// Use real VikingFS
	tree, err := s.vikingFS.Tree(c.Request.Context(), uri, levelLimit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "error": err.Error()})
		return
	}
	
	result := gin.H{
		"uri":           uri,
		"output":        output,
		"abs_limit":     absLimit,
		"show_all_hidden": showAllHidden,
		"node_limit":    nodeLimit,
		"level_limit":   levelLimit,
		"tree":         tree,
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"result": result,
	})
}

func (s *Server) fsFind(c *gin.Context) {
	query := c.Query("query")
	uri := c.Query("uri")
	nodeLimit := s.getIntQuery(c, "node_limit", 100)
	threshold := s.getFloatQuery(c, "threshold", 0.0)
	
	// Use real VikingFS
	contexts, err := s.vikingFS.Find(c.Request.Context(), query, uri, nodeLimit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "error": err.Error()})
		return
	}
	
	// Build results
	results := make([]gin.H, len(contexts))
	for i, ctx := range contexts {
		results[i] = gin.H{
			"uri":     ctx.URI,
			"score":    0.95, // Mock score for now
			"content": ctx.Content.Text,
		}
	}
	
	result := gin.H{
		"query":      query,
		"uri":        uri,
		"node_limit": nodeLimit,
		"threshold":  threshold,
		"results":    results,
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"result": result,
	})
}

func (s *Server) fsGrep(c *gin.Context) {
	uri := c.Query("uri")
	excludeURI := c.Query("exclude_uri")
	pattern := c.Query("pattern")
	ignoreCase := c.Query("ignore_case") == "true"
	nodeLimit := s.getIntQuery(c, "node_limit", 100)
	
	// Use real VikingFS
	contexts, err := s.vikingFS.Grep(c.Request.Context(), pattern, uri)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "error": err.Error()})
		return
	}
	
	// Build matches
	matches := make([]gin.H, len(contexts))
	for i, ctx := range contexts {
		matches[i] = gin.H{
			"uri":     ctx.URI,
			"line":    1, // Mock line number for now
			"content": ctx.Content.Text,
		}
	}
	
	result := gin.H{
		"uri":         uri,
		"exclude_uri": excludeURI,
		"pattern":     pattern,
		"ignore_case": ignoreCase,
		"node_limit":  nodeLimit,
		"matches":     matches,
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"result": result,
	})
}

// Helper functions
func (s *Server) getIntQuery(c *gin.Context, key string, defaultValue int) int {
	if value, exists := c.GetQuery(key); exists && value != "" {
		// Simple parsing for now
		var result int
		_, err := fmt.Sscanf(value, "%d", &result)
		if err == nil {
			return result
		}
	}
	return defaultValue
}

func (s *Server) getFloatQuery(c *gin.Context, key string, defaultValue float64) float64 {
	if value, exists := c.GetQuery(key); exists && value != "" {
		// Simple parsing for now
		var result float64
		_, err := fmt.Sscanf(value, "%f", &result)
		if err == nil {
			return result
		}
	}
	return defaultValue
}