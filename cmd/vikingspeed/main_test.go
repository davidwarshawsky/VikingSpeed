package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestPingRoute(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	r := setupRouter()

	// Create request
	req, err := http.NewRequest("GET", "/ping", nil)
	assert.NoError(t, err)

	// Record response
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	// Check status
	assert.Equal(t, http.StatusOK, rr.Code)

	// Check body
	expected := `{"message":"pong"}`
	assert.JSONEq(t, expected, rr.Body.String())
}

func setupRouter() *gin.Engine {
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})
	return r
}