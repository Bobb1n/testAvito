package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"testAvito/internal/transport/http/handlers"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreatePR(t *testing.T) {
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

	assert.Equal(t, http.StatusCreated, prW.Code)

	var prResponse map[string]interface{}
	err := json.Unmarshal(prW.Body.Bytes(), &prResponse)
	require.NoError(t, err)

	pr, ok := prResponse["pr"].(map[string]interface{})
	require.True(t, ok, "pr should be map[string]interface{}")
	assert.Equal(t, "pr-1", pr["pull_request_id"])
	assert.Equal(t, "OPEN", pr["status"])
	assert.Equal(t, "u1", pr["author_id"])

	reviewers, ok := pr["assigned_reviewers"].([]interface{})
	require.True(t, ok, "reviewers should be []interface{}")
	assert.LessOrEqual(t, len(reviewers), 2)
	assert.GreaterOrEqual(t, len(reviewers), 1)

	for _, reviewer := range reviewers {
		assert.NotEqual(t, "u1", reviewer)
	}
}

func TestMergePR(t *testing.T) {
	cleanupDB()
	handler := setupHandlers(t)

	// Создаем команду и PR
	setupTeamAndPR(t, handler)

	// Мержим PR
	mergeBody := map[string]interface{}{
		"pull_request_id": "pr-1",
	}
	mergeJSON, _ := json.Marshal(mergeBody)

	req := httptest.NewRequest("POST", "/pullRequest/merge", bytes.NewBuffer(mergeJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.MergePullRequest(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	pr, ok := response["pr"].(map[string]interface{})
	require.True(t, ok, "pr should be map[string]interface{}")
	assert.Equal(t, "MERGED", pr["status"])
	assert.NotNil(t, pr["mergedAt"])
}

func TestMergePR_Idempotent(t *testing.T) {
	cleanupDB()
	handler := setupHandlers(t)

	setupTeamAndPR(t, handler)

	mergeBody := map[string]interface{}{
		"pull_request_id": "pr-1",
	}
	mergeJSON, _ := json.Marshal(mergeBody)

	req1 := httptest.NewRequest("POST", "/pullRequest/merge", bytes.NewBuffer(mergeJSON))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	handler.MergePullRequest(w1, req1)
	require.Equal(t, http.StatusOK, w1.Code)

	req2 := httptest.NewRequest("POST", "/pullRequest/merge", bytes.NewBuffer(mergeJSON))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	handler.MergePullRequest(w2, req2)

	assert.Equal(t, http.StatusOK, w2.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w2.Body.Bytes(), &response)
	require.NoError(t, err)

	pr, ok := response["pr"].(map[string]interface{})
	require.True(t, ok, "pr should be map[string]interface{}")
	assert.Equal(t, "MERGED", pr["status"])
}

func TestReassignReviewer(t *testing.T) {
	cleanupDB()
	handler := setupHandlers(t)

	setupTeamAndPR(t, handler)

	reassignBody := map[string]interface{}{
		"pull_request_id": "pr-1",
		"old_user_id":     "u2",
	}
	reassignJSON, _ := json.Marshal(reassignBody)

	req := httptest.NewRequest("POST", "/pullRequest/reassign", bytes.NewBuffer(reassignJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ReassignReviewer(w, req)

	assert.True(t, w.Code == http.StatusOK || w.Code == http.StatusConflict)
}

func TestReassignReviewer_MergedPR(t *testing.T) {
	cleanupDB()
	handler := setupHandlers(t)

	setupTeamAndPR(t, handler)

	mergeBody := map[string]interface{}{
		"pull_request_id": "pr-1",
	}
	mergeJSON, _ := json.Marshal(mergeBody)

	mergeReq := httptest.NewRequest("POST", "/pullRequest/merge", bytes.NewBuffer(mergeJSON))
	mergeReq.Header.Set("Content-Type", "application/json")
	mergeW := httptest.NewRecorder()
	handler.MergePullRequest(mergeW, mergeReq)
	require.Equal(t, http.StatusOK, mergeW.Code)

	reassignBody := map[string]interface{}{
		"pull_request_id": "pr-1",
		"old_user_id":     "u2",
	}
	reassignJSON, _ := json.Marshal(reassignBody)

	req := httptest.NewRequest("POST", "/pullRequest/reassign", bytes.NewBuffer(reassignJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ReassignReviewer(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)

	var errorResponse map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &errorResponse)
	require.NoError(t, err)

	error, ok := errorResponse["error"].(map[string]interface{})
	require.True(t, ok, "error should be map[string]interface{}")
	assert.Equal(t, "PR_MERGED", error["code"])
}

func setupTeamAndPR(t *testing.T, handler *handlers.HandlerFacade) {
	teamBody := map[string]interface{}{
		"team_name": "backend",
		"members": []map[string]interface{}{
			{"user_id": "u1", "username": "Alice", "is_active": true},
			{"user_id": "u2", "username": "Bob", "is_active": true},
			{"user_id": "u3", "username": "Charlie", "is_active": true},
		},
	}
	teamJSON, _ := json.Marshal(teamBody)

	teamReq := httptest.NewRequest("POST", "/team/add", bytes.NewBuffer(teamJSON))
	teamReq.Header.Set("Content-Type", "application/json")
	teamW := httptest.NewRecorder()
	handler.CreateTeam(teamW, teamReq)
	require.Equal(t, http.StatusCreated, teamW.Code)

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
}
