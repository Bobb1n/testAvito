package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"testAvito/internal/repository/postgres"
	"testAvito/internal/transport/http/handlers"
	"testAvito/internal/usecase/service"
	"testAvito/pkg/logger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupHandlers(t *testing.T) *handlers.HandlerFacade {
	teamRepo := postgres.NewTeamRepository(testDB.Pool)
	userRepo := postgres.NewUserRepository(testDB.Pool)
	pullRequestRepo := postgres.NewPullRequestRepository(testDB.Pool)
	statsRepo := postgres.NewStatsRepository(testDB.Pool)

	teamService := service.NewTeamService(teamRepo, userRepo, pullRequestRepo)
	userService := service.NewUserService(userRepo, pullRequestRepo)
	pullRequestService := service.NewPullRequestService(pullRequestRepo, teamRepo, userRepo)
	statsService := service.NewStatsService(statsRepo)

	log, err := logger.NewLogger("test")
	require.NoError(t, err)

	return handlers.NewHandlerFacade(teamService, userService, pullRequestService, statsService, log)
}

func TestCreateTeam(t *testing.T) {
	cleanupDB()
	handler := setupHandlers(t)

	body := map[string]interface{}{
		"team_name": "backend",
		"members": []map[string]interface{}{
			{"user_id": "u1", "username": "Alice", "is_active": true},
			{"user_id": "u2", "username": "Bob", "is_active": true},
		},
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/team/add", bytes.NewBuffer(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateTeam(w, req)

	if w.Code != http.StatusCreated {
		t.Logf("Unexpected status code: %d, body: %s", w.Code, w.Body.String())
		var errorResp map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err == nil {
			t.Logf("Error response: %+v", errorResp)
		}
	}
	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	require.NotNil(t, response["team"], "team field is missing in response")

	team, ok := response["team"].(map[string]interface{})
	require.True(t, ok, "team should be map[string]interface{}")
	assert.Equal(t, "backend", team["team_name"])
	assert.Len(t, team["members"], 2)
}

func TestCreateTeam_Duplicate(t *testing.T) {
	cleanupDB()
	handler := setupHandlers(t)

	body := map[string]interface{}{
		"team_name": "frontend",
		"members": []map[string]interface{}{
			{"user_id": "u3", "username": "Charlie", "is_active": true},
		},
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/team/add", bytes.NewBuffer(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.CreateTeam(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)

	req2 := httptest.NewRequest("POST", "/team/add", bytes.NewBuffer(bodyJSON))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	handler.CreateTeam(w2, req2)

	assert.Equal(t, http.StatusBadRequest, w2.Code)

	var errorResponse map[string]interface{}
	err := json.Unmarshal(w2.Body.Bytes(), &errorResponse)
	require.NoError(t, err)

	error, ok := errorResponse["error"].(map[string]interface{})
	require.True(t, ok, "error should be map[string]interface{}")
	assert.Equal(t, "TEAM_EXISTS", error["code"])
}

func TestGetTeam(t *testing.T) {
	cleanupDB()
	handler := setupHandlers(t)

	body := map[string]interface{}{
		"team_name": "devops",
		"members": []map[string]interface{}{
			{"user_id": "u4", "username": "David", "is_active": true},
			{"user_id": "u5", "username": "Eve", "is_active": true},
		},
	}
	bodyJSON, _ := json.Marshal(body)

	createReq := httptest.NewRequest("POST", "/team/add", bytes.NewBuffer(bodyJSON))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()
	handler.CreateTeam(createW, createReq)
	require.Equal(t, http.StatusCreated, createW.Code)

	req := httptest.NewRequest("GET", "/team/get?team_name=devops", nil)
	w := httptest.NewRecorder()

	handler.GetTeam(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "devops", response["team_name"])
	assert.Len(t, response["members"], 2)
}

func TestGetTeam_NotFound(t *testing.T) {
	cleanupDB()
	handler := setupHandlers(t)

	req := httptest.NewRequest("GET", "/team/get?team_name=nonexistent", nil)
	w := httptest.NewRecorder()

	handler.GetTeam(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
