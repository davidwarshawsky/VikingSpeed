package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHealthCheck(t *testing.T) {
	server := NewServer()
	
	req, err := http.NewRequest("GET", "/health", nil)
	require.NoError(t, err)
	
	rr := httptest.NewRecorder()
	server.router.ServeHTTP(rr, req)
	
	assert.Equal(t, http.StatusOK, rr.Code)
	
	expected := `{"healthy":true,"status":"ok","user_id":"default","version":"0.2.6"}`
	assert.JSONEq(t, expected, rr.Body.String())
}

func TestReadinessCheck(t *testing.T) {
	server := NewServer()
	
	req, err := http.NewRequest("GET", "/ready", nil)
	require.NoError(t, err)
	
	rr := httptest.NewRecorder()
	server.router.ServeHTTP(rr, req)
	
	assert.Equal(t, http.StatusOK, rr.Code)
	
	expected := `{"checks":{"agfs":"ok","api_key_manager":"ok","vectordb":"ok"},"status":"ready"}`
	assert.JSONEq(t, expected, rr.Body.String())
}

func TestSystemStatus(t *testing.T) {
	server := NewServer()
	
	req, err := http.NewRequest("GET", "/api/v1/system/status", nil)
	require.NoError(t, err)
	
	rr := httptest.NewRecorder()
	server.router.ServeHTTP(rr, req)
	
	assert.Equal(t, http.StatusOK, rr.Code)
	
	expected := `{"result":{"initialized":true,"user":"default"},"status":"ok"}`
	assert.JSONEq(t, expected, rr.Body.String())
}

func TestFSList(t *testing.T) {
	server := NewServer()
	
	req, err := http.NewRequest("GET", "/api/v1/fs/ls?uri=viking://", nil)
	require.NoError(t, err)
	
	rr := httptest.NewRecorder()
	server.router.ServeHTTP(rr, req)
	
	assert.Equal(t, http.StatusOK, rr.Code)
	
	// Check that response contains expected fields
	var response map[string]interface{}
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)
	
	assert.Equal(t, "ok", response["status"])
	result := response["result"].(map[string]interface{})
	assert.Equal(t, "viking://", result["uri"])
	assert.Equal(t, false, result["simple"])
	assert.Equal(t, false, result["recursive"])
	items := result["items"].([]interface{})
	assert.Len(t, items, 1) // Now using real VikingFS which returns 1 context
	assert.Equal(t, "viking://", items[0].(map[string]interface{})["uri"])
}

func TestFSListRecursive(t *testing.T) {
	server := NewServer()
	
	req, err := http.NewRequest("GET", "/api/v1/fs/ls?uri=viking://&recursive=true", nil)
	require.NoError(t, err)
	
	rr := httptest.NewRecorder()
	server.router.ServeHTTP(rr, req)
	
	assert.Equal(t, http.StatusOK, rr.Code)
	
	var response map[string]interface{}
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)
	
	result := response["result"].(map[string]interface{})
	assert.Equal(t, true, result["recursive"])
	items := result["items"].([]interface{})
	assert.Len(t, items, 1) // Still 1 context even with recursive
}

func TestFSTree(t *testing.T) {
	server := NewServer()
	
	req, err := http.NewRequest("GET", "/api/v1/fs/tree?uri=viking://", nil)
	require.NoError(t, err)
	
	rr := httptest.NewRecorder()
	server.router.ServeHTTP(rr, req)
	
	assert.Equal(t, http.StatusOK, rr.Code)
	
	var response map[string]interface{}
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)
	
	assert.Equal(t, "ok", response["status"])
	result := response["result"].(map[string]interface{})
	assert.Equal(t, "viking://", result["uri"])
	tree := result["tree"].(string)
	assert.Contains(t, tree, "viking://")
	assert.Contains(t, tree, "├── resources/")
}

func TestFSFind(t *testing.T) {
	server := NewServer()
	
	req, err := http.NewRequest("GET", "/api/v1/fs/find?query=vikingspeed&uri=viking://", nil)
	require.NoError(t, err)
	
	rr := httptest.NewRecorder()
	server.router.ServeHTTP(rr, req)
	
	assert.Equal(t, http.StatusOK, rr.Code)
	
	var response map[string]interface{}
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)
	
	assert.Equal(t, "ok", response["status"])
	result := response["result"].(map[string]interface{})
	assert.Equal(t, "vikingspeed", result["query"])
	assert.Equal(t, "viking://", result["uri"])
	results := result["results"].([]interface{})
	assert.Len(t, results, 1) // Now using real VikingFS which returns 1 context
}

func TestFSGrep(t *testing.T) {
	server := NewServer()
	
	req, err := http.NewRequest("GET", "/api/v1/fs/grep?pattern=vikingspeed&uri=viking://", nil)
	require.NoError(t, err)
	
	rr := httptest.NewRecorder()
	server.router.ServeHTTP(rr, req)
	
	assert.Equal(t, http.StatusOK, rr.Code)
	
	var response map[string]interface{}
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)
	
	assert.Equal(t, "ok", response["status"])
	result := response["result"].(map[string]interface{})
	assert.Equal(t, "vikingspeed", result["pattern"])
	assert.Equal(t, "viking://", result["uri"])
	matches := result["matches"].([]interface{})
	assert.Len(t, matches, 1) // Now using real VikingFS which returns 1 context
}