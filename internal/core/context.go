package core

import (
	"fmt"
	"sync/atomic"
	"time"
)

var counter uint64

// ResourceContentType represents the type of resource content
type ResourceContentType string

const (
	ContentTypeText   ResourceContentType = "text"
	ContentTypeImage  ResourceContentType = "image"
	ContentTypeVideo  ResourceContentType = "video"
	ContentTypeAudio  ResourceContentType = "audio"
	ContentTypeBinary ResourceContentType = "binary"
)

// ContextType represents the type of context
type ContextType string

const (
	ContextTypeSkill    ContextType = "skill"
	ContextTypeMemory  ContextType = "memory"
	ContextTypeResource ContextType = "resource"
)

// ContextLevel represents the context level (L0/L1/L2) for vector indexing
type ContextLevel int

const (
	ContextLevelAbstract ContextLevel = 0 // L0: abstract
	ContextLevelOverview ContextLevel = 1 // L1: overview
	ContextLevelDetail   ContextLevel = 2 // L2: detail/content
)

// Vectorize represents content that can be vectorized
type Vectorize struct {
	Text  string
	Image string // Future support
	Video string // Future support
	Audio string // Future support
}

func NewVectorize(text string) *Vectorize {
	return &Vectorize{
		Text: text,
	}
}

// Context represents a unified context in VikingSpeed
type Context struct {
	ID            string
	Type          ContextType
	Level         ContextLevel
	ContentType   ResourceContentType
	URI           string
	Content       *Vectorize
	Metadata      map[string]interface{}
	CreatedAt     time.Time
	UpdatedAt     time.Time
	UserID        string
	SessionID     string
	ParentContext string
}

func NewContext(
	contextType ContextType,
	level ContextLevel,
	contentType ResourceContentType,
	uri string,
	content *Vectorize,
) *Context {
	
	return &Context{
		ID:          generateID(),
		Type:         contextType,
		Level:        level,
		ContentType:  contentType,
		URI:          uri,
		Content:      content,
		Metadata:     make(map[string]interface{}),
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
		UserID:       "default",
		SessionID:    generateID(),
	}
}

func generateID() string {
	// Simple ID generation with counter to avoid collisions
	id := atomic.AddUint64(&counter, 1)
	return "ctx_" + time.Now().Format("20060102150405") + "_" + fmt.Sprint(id)
}

// ContextManager manages contexts in VikingSpeed
type ContextManager struct {
	contexts map[string]*Context
}

func NewContextManager() *ContextManager {
	return &ContextManager{
		contexts: make(map[string]*Context),
	}
}

func (cm *ContextManager) AddContext(ctx *Context) error {
	cm.contexts[ctx.ID] = ctx
	return nil
}

func (cm *ContextManager) GetContext(id string) (*Context, bool) {
	ctx, exists := cm.contexts[id]
	return ctx, exists
}

func (cm *ContextManager) ListContexts() []*Context {
	var result []*Context
	for _, ctx := range cm.contexts {
		result = append(result, ctx)
	}
	return result
}

func (cm *ContextManager) ListContextsByType(ctxType ContextType) []*Context {
	var result []*Context
	for _, ctx := range cm.contexts {
		if ctx.Type == ctxType {
			result = append(result, ctx)
		}
	}
	return result
}