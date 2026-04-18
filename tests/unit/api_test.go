package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"./src/config"
	"./src/core"
)

func setupRouter() *core.Server {
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{
		Server: config.ServerConfig{
			Host: "localhost", 
			Port: "8080",
		},
	}
	server, _ := core.NewServer(cfg)
	return server
}

func TestHealthEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	router := setupRouter()
	
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.Router().ServeHTTP(w, req)
	
	assert.Equal(t, 200, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "ok", response["status"])
}

func TestDeviceRegistration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	router := setupRouter()
	
	deviceData := map[string]string{
		"name": "Test Device",
		"type": "sensor",
	}
	jsonData, _ := json.Marshal(deviceData)
	
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/devices/register", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	router.Router().ServeHTTP(w, req)
	
	assert.Equal(t, 200, w.Code)
}