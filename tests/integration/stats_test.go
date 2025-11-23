package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetStats(t *testing.T) {
	cleanupDB()
	handler := setupHandlers(t)

	teamBody := map[string]interface{}{
		"team_name": "backend",
		"members": []map[string]interface{}{
			{"user_id": "u1", "username": "Alice", "is_active": true},
			{"user_id": "u2", "username": "Bob", "is_active": true},
		},
	}
	teamJSON, _ := json.Marshal(teamBody)

	req := httptest.NewRequest("POST", "/team/add", bytes.NewBuffer(teamJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.CreateTeam(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	prBody := map[string]interface{}{
		"pull_request_id":   "pr-1",
		"pull_request_name": "Test PR",
		"author_id":         "u1",
	}
	prJSON, _ := json.Marshal(prBody)

	prReq := httptest.NewRequest("POST", "/pullRequest/create", bytes.NewBuffer(prJSON))
	prReq.Header.Set("Content-Type", "application/json")
	prW := httptest.NewRecorder()
	handler.CreatePullRequest(prW, prReq)
	require.Equal(t, http.StatusCreated, prW.Code)

	statsReq := httptest.NewRequest("GET", "/stats", nil)
	statsW := httptest.NewRecorder()

	handler.GetStats(statsW, statsReq)

	assert.Equal(t, http.StatusOK, statsW.Code)

	var response map[string]interface{}
	err := json.Unmarshal(statsW.Body.Bytes(), &response)
	require.NoError(t, err)

	users, ok := response["users"].([]interface{})
	require.True(t, ok, "users should be []interface{}")
	assert.Greater(t, len(users), 0)

	foundU1 := false
	for _, userInterface := range users {
		user, ok := userInterface.(map[string]interface{})
		require.True(t, ok, "user should be map[string]interface{}")
		if user["user_id"] == "u1" {
			foundU1 = true
			assert.Greater(t, user["total_prs_authored"], float64(0))
			break
		}
	}
	assert.True(t, foundU1, "User u1 should be in stats")
}
