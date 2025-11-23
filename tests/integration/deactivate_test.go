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

func TestDeactivateTeamUsers(t *testing.T) {
	cleanupDB()
	handler := setupHandlers(t)

	teamBody := map[string]interface{}{
		"team_name": "backend",
		"members": []map[string]interface{}{
			{"user_id": "u1", "username": "Alice", "is_active": true},
			{"user_id": "u2", "username": "Bob", "is_active": true},
			{"user_id": "u3", "username": "Charlie", "is_active": true},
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

	deactivateBody := map[string]interface{}{
		"team_name": "backend",
	}
	deactivateJSON, _ := json.Marshal(deactivateBody)

	deactivateReq := httptest.NewRequest("POST", "/team/deactivate", bytes.NewBuffer(deactivateJSON))
	deactivateReq.Header.Set("Content-Type", "application/json")
	deactivateW := httptest.NewRecorder()

	handler.DeactivateTeamUsers(deactivateW, deactivateReq)

	assert.Equal(t, http.StatusOK, deactivateW.Code)

	var response map[string]interface{}
	err := json.Unmarshal(deactivateW.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "backend", response["team_name"])

	users, ok := response["users"].([]interface{})
	require.True(t, ok, "users should be []interface{}")
	assert.Greater(t, len(users), 0)

	for _, userInterface := range users {
		user, ok := userInterface.(map[string]interface{})
		require.True(t, ok, "user should be map[string]interface{}")
		assert.Equal(t, false, user["is_active"])
	}
}
