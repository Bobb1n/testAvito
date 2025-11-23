package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

var ErrTeamCreationFailed = errors.New("team creation failed")

func PrepareTestData(baseURL string, teams int, usersPerTeam int) error {
	client := &http.Client{Timeout: 30 * time.Second}

	fmt.Printf("Preparing test data: %d teams, %d users per team...\n", teams, usersPerTeam)

	userID := 1
	for teamID := 1; teamID <= teams; teamID++ {
		members := createTeamMembers(usersPerTeam, &userID)

		body := map[string]interface{}{
			"team_name": fmt.Sprintf("team_%d", teamID),
			"members":   members,
		}

		bodyJSON, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal team %d: %w", teamID, err)
		}

		if err := createOrUpdateTeam(client, baseURL, teamID, bodyJSON); err != nil {
			return err
		}

		if teamID%5 == 0 {
			fmt.Printf("  Created %d/%d teams...\n", teamID, teams)
		}
	}

	fmt.Printf("Test data prepared successfully!\n")
	return nil
}

func createTeamMembers(usersPerTeam int, userID *int) []map[string]interface{} {
	members := make([]map[string]interface{}, 0, usersPerTeam)
	for i := 0; i < usersPerTeam; i++ {
		members = append(members, map[string]interface{}{
			"user_id":   fmt.Sprintf("u%d", *userID),
			"username":  fmt.Sprintf("User%d", *userID),
			"is_active": true,
		})
		*userID++
	}
	return members
}

func createOrUpdateTeam(client *http.Client, baseURL string, teamID int, bodyJSON []byte) error {
	req, err := http.NewRequest("POST", baseURL+"/team/add", bytes.NewBuffer(bodyJSON))
	if err != nil {
		return fmt.Errorf("failed to create request for team %d: %w", teamID, err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to create team %d: %w", teamID, err)
	}

	var errorResp struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if resp.StatusCode == 400 {
		_ = json.NewDecoder(resp.Body).Decode(&errorResp)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode == 400 && errorResp.Error.Code == "TEAM_EXISTS" {
		return updateExistingTeam(client, baseURL, teamID, bodyJSON)
	}

	if resp.StatusCode >= 400 {
		return fmt.Errorf("%w: team %d creation failed with status %d", ErrTeamCreationFailed, teamID, resp.StatusCode)
	}

	return nil
}

func updateExistingTeam(client *http.Client, baseURL string, teamID int, bodyJSON []byte) error {
	updateReq, err := http.NewRequest("POST", baseURL+"/team/update", bytes.NewBuffer(bodyJSON))
	if err != nil {
		return fmt.Errorf("failed to create update request for team %d: %w", teamID, err)
	}
	updateReq.Header.Set("Content-Type", "application/json")

	updateResp, err := client.Do(updateReq)
	if err != nil {
		return fmt.Errorf("failed to update team %d: %w", teamID, err)
	}
	_, _ = io.Copy(io.Discard, updateResp.Body)
	_ = updateResp.Body.Close()

	if updateResp.StatusCode >= 400 {
		return fmt.Errorf("%w: team %d update failed with status %d", ErrTeamCreationFailed, teamID, updateResp.StatusCode)
	}

	return nil
}
