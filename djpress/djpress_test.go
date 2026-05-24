package djpress

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Test 1: Does the Engine successfully find and execute a valid route?
func TestEngineRouting(t *testing.T) {
	// 1. Setup a fresh Engine
	engine := New()
	
	// 2. Register a test route
	engine.GET("/hello", func(c *Context) {
		c.String(200, "hello world")
	})

	// 3. Create a fake "offline" request (Simulating a browser)
	req := httptest.NewRequest("GET", "/hello", nil)
	
	// 4. Create a fake ResponseWriter to capture the output
	w := httptest.NewRecorder()

	// 5. Execute our Engine's core router directly
	engine.ServeHTTP(w, req)

	// 6. Assertions: Did the Engine do the right thing?
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", w.Code)
	}
	
	if w.Body.String() != "hello world" {
		t.Errorf("Expected body 'hello world', got '%s'", w.Body.String())
	}
}

// Test 2: Does the Engine correctly return a 404 when a route is missing?
func TestEngineNotFound(t *testing.T) {
	// 1. Setup an empty Engine (We are NOT registering any routes)
	engine := New()

	// 2. Create a fake request for a page that does not exist
	req := httptest.NewRequest("GET", "/missing-page", nil)
	res := httptest.NewRecorder()

	// 3. Execute
	engine.ServeHTTP(res, req)

	// 4. Assertions
	if res.Code != http.StatusNotFound {
		t.Errorf("Expected status code 404, got %d", res.Code)
	}
}

// Test 3: NEW - Testing the Context JSON Helper
func TestContextJSON(t *testing.T) {
	engine := New()

	// 1. Setup a route that sends a JSON response
	engine.GET("/api/data", func(c *Context){
		c.JSON(http.StatusCreated, map[string]string{"status": "ok"})
	})

	// 2. Create our fakes and execute
	req := httptest.NewRequest("GET", "/api/data", nil)
	res := httptest.NewRecorder()
	engine.ServeHTTP(res, req)

	// 3. Assertion A: Check the Status Code
	if res.Code != http.StatusCreated {
		t.Errorf("Expected status code 201, got %d", res.Code)
	}

	// 4. Assertion B: Check the HTTP Headers
	contentType := res.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type application/json, got '%s'", contentType)
	}

	// 5. Assertion C: Parse and verify the exact JSON payload
	var response map[string]string
	err := json.Unmarshal(res.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Failed to parse JSON response: %v", err)
	}
	
	if response["status"] != "ok" {
		t.Errorf("Expected JSON status 'ok', got '%s'", response["status"])
	}

}

func TestPostAndJSON(t *testing.T) {
	engine := New()

	//// 1. Define a dummy struct for testing
	type Payload struct {
		Message string `json:"message"`
	}

	// 2. Register a POST route that reads JSON and echoes it back
	engine.POST("/echo", func(c *Context){
		var p Payload
		if err :=c.BindJSON(&p); err != nil {
			c.String(http.StatusBadRequest, "bad request")
		}
		// If successful, send a 201 Created status
		c.String(http.StatusCreated, "Received: "+p.Message)
	})

	// 3. Forge the incoming JSON Body
	// bytes.NewBuffer turns a raw string into an io.Reader stream that httptest requires
	jsonBody := []byte(`{"message": "hello framework"}`)
	bodyReader := bytes.NewBuffer(jsonBody)

	// 4. Create the fake POST request
	req := httptest.NewRequest("POST", "/echo", bodyReader)
	res := httptest.NewRecorder()

	// 5.Execute 
	engine.ServeHTTP(res, req)

	// 6.Assertions
	if res.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", res.Code)
	}

	expectedBody := "Received: hello framework"
	if res.Body.String() != expectedBody {
		t.Errorf("Expected body '%s', got '%s'", expectedBody, res.Body.String())
	}

}

// Test for the PUT method routing and JSON parsing
func TestPutRouting(t *testing.T) {
	engine := New()

	type UpdatePayload struct {
		Role string `json:"role"`
	}

	// 1. Register a PUT route for updates
	engine.PUT("/users/1/role", func(c *Context) {
		var p UpdatePayload
		if err := c.BindJSON(&p); err != nil {
			c.String(http.StatusBadRequest, "bad request")
			return
		}
		
		// If successful, confirm the update
		c.String(http.StatusOK, "Role updated to: "+p.Role)
	})

	// 2. Forge the incoming JSON Body
	jsonBody := []byte(`{"role": "admin"}`)
	bodyReader := bytes.NewBuffer(jsonBody)

	// 3. Create the fake PUT request
	req := httptest.NewRequest("PUT", "/users/1/role", bodyReader)
	w := httptest.NewRecorder()

	// 4. Execute
	engine.ServeHTTP(w, req)

	// 5. Assertions
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	expectedBody := "Role updated to: admin"
	if w.Body.String() != expectedBody {
		t.Errorf("Expected body '%s', got '%s'", expectedBody, w.Body.String())
	}
}

// Test for the DELETE method routing
func TestDeleteRouting(t *testing.T) {
	engine := New()

	engine.DELETE("/remove", func(c *Context) {
		c.String(http.StatusOK, "deleted")
	})

	req := httptest.NewRequest("DELETE", "/remove", nil)
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}
