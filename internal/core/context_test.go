package core

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContextCreation(t *testing.T) {
	// Create a vectorize object
	vec := NewVectorize("test content")
	assert.Equal(t, "test content", vec.Text)
	
	// Create a context
	ctx := NewContext(
		ContextTypeResource,
		ContextLevelDetail,
		ContentTypeText,
		"viking://resources/test",
		vec,
	)
	
	// Verify context properties
	assert.Equal(t, ContextTypeResource, ctx.Type)
	assert.Equal(t, ContextLevelDetail, ctx.Level)
	assert.Equal(t, ContentTypeText, ctx.ContentType)
	assert.Equal(t, "viking://resources/test", ctx.URI)
	assert.Equal(t, "test content", ctx.Content.Text)
	assert.Equal(t, "default", ctx.UserID)
	assert.NotEmpty(t, ctx.ID)
	assert.NotEmpty(t, ctx.SessionID)
	assert.NotEmpty(t, ctx.CreatedAt)
	assert.NotEmpty(t, ctx.UpdatedAt)
	assert.NotNil(t, ctx.Metadata)
}

func TestContextManager(t *testing.T) {
	// Create context manager
	cm := NewContextManager()
	assert.NotNil(t, cm)
	
	// Add contexts
	vec1 := NewVectorize("content 1")
	ctx1 := NewContext(ContextTypeResource, ContextLevelDetail, ContentTypeText, "viking://res1", vec1)
	
	vec2 := NewVectorize("content 2")
	ctx2 := NewContext(ContextTypeMemory, ContextLevelOverview, ContentTypeText, "viking://mem1", vec2)
	
	err := cm.AddContext(ctx1)
	require.NoError(t, err)
	
	err = cm.AddContext(ctx2)
	require.NoError(t, err)
	
	// Test get context
	retrieved, exists := cm.GetContext(ctx1.ID)
	require.True(t, exists)
	assert.Equal(t, ctx1.ID, retrieved.ID)
	assert.Equal(t, ctx1.Content.Text, retrieved.Content.Text)
	
	// Test list all contexts
	allContexts := cm.ListContexts()
	assert.Len(t, allContexts, 2)
	
	// Test list by type
	resources := cm.ListContextsByType(ContextTypeResource)
	assert.Len(t, resources, 1)
	assert.Equal(t, ContextTypeResource, resources[0].Type)
	
	memories := cm.ListContextsByType(ContextTypeMemory)
	assert.Len(t, memories, 1)
	assert.Equal(t, ContextTypeMemory, memories[0].Type)
}

func TestContextTypes(t *testing.T) {
	// Test resource content types
	assert.Equal(t, ContentTypeText, ContentTypeText)
	assert.Equal(t, ContentTypeImage, ContentTypeImage)
	assert.Equal(t, ContentTypeVideo, ContentTypeVideo)
	assert.Equal(t, ContentTypeAudio, ContentTypeAudio)
	assert.Equal(t, ContentTypeBinary, ContentTypeBinary)
	
	// Test context types
	assert.Equal(t, ContextTypeSkill, ContextTypeSkill)
	assert.Equal(t, ContextTypeMemory, ContextTypeMemory)
	assert.Equal(t, ContextTypeResource, ContextTypeResource)
	
	// Test context levels
	assert.Equal(t, ContextLevelAbstract, ContextLevel(0))
	assert.Equal(t, ContextLevelOverview, ContextLevel(1))
	assert.Equal(t, ContextLevelDetail, ContextLevel(2))
}

func TestContextTimestamps(t *testing.T) {
	vec := NewVectorize("test")
	ctx := NewContext(ContextTypeResource, ContextLevelDetail, ContentTypeText, "viking://test", vec)
	
	// CreatedAt and UpdatedAt should be set
	assert.True(t, ctx.CreatedAt.Before(time.Now().Add(1*time.Second)))
	assert.True(t, ctx.CreatedAt.After(time.Now().Add(-1*time.Second)))
	assert.True(t, ctx.UpdatedAt.Before(time.Now().Add(1*time.Second)))
	assert.True(t, ctx.UpdatedAt.After(time.Now().Add(-1*time.Second)))
	
	// Both should be in UTC
	assert.Equal(t, "UTC", ctx.CreatedAt.Location().String())
	assert.Equal(t, "UTC", ctx.UpdatedAt.Location().String())
}