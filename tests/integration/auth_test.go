package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// NOTE: This test assumes the server is running on localhost:8080
// You can run this after `make run` or `make up`.

var baseURL = "http://localhost:8080"

func TestFullAuthFlow(t *testing.T) {
	// Skip if server is not reachable
	if !isServerUp(baseURL) {
		t.Skip("Server is not running at " + baseURL + ", skipping integration test")
	}

	client := &http.Client{Timeout: 5 * time.Second}
	email := "integration-" + time.Now().Format("20060102150405") + "@test.com"
	password := "securePass123"

	// 1. Register
	t.Run("Register", func(t *testing.T) {
		payload := map[string]string{
			"email":    email,
			"password": password,
		}
		body, _ := json.Marshal(payload)

		resp, err := client.Post(baseURL+"/auth/register", "application/json", bytes.NewBuffer(body))
		assert.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)
	})

	var accessToken string
	var refreshToken string

	// 2. Login
	t.Run("Login", func(t *testing.T) {
		payload := map[string]string{
			"email":    email,
			"password": password,
		}
		body, _ := json.Marshal(payload)

		resp, err := client.Post(baseURL+"/auth/login", "application/json", bytes.NewBuffer(body))
		assert.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var res map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&res)

		tokens := res["tokens"].(map[string]interface{})
		accessToken = tokens["access_token"].(string)
		refreshToken = tokens["refresh_token"].(string)

		assert.NotEmpty(t, accessToken)
		assert.NotEmpty(t, refreshToken)
	})

	// 3. Me (Protected)
	t.Run("GetMe", func(t *testing.T) {
		req, _ := http.NewRequest("GET", baseURL+"/auth/me", nil)
		req.Header.Set("Authorization", "Bearer "+accessToken)

		resp, err := client.Do(req)
		assert.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	// 4. Refresh
	t.Run("Refresh", func(t *testing.T) {
		payload := map[string]string{
			"refresh_token": refreshToken,
		}
		body, _ := json.Marshal(payload)

		resp, err := client.Post(baseURL+"/auth/refresh", "application/json", bytes.NewBuffer(body))
		assert.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var res map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&res)

		newAccessToken := res["access_token"].(string)
		assert.NotEmpty(t, newAccessToken)
		assert.NotEqual(t, accessToken, newAccessToken)
	})
}

func isServerUp(url string) bool {
	_, err := http.Get(url + "/swagger/index.html") // Using swagger as health check
	return err == nil
}
