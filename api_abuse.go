package wallarm

import (
	"encoding/json"
	"errors"
	"fmt"
)

type (
	// APIAbuse manages API Abuse Prevention profiles. A profile sets, per bot
	// type, the detection sensitivity and the reaction to a detected bot for the
	// applications assigned to it. An application belongs to at most one profile:
	// a create or an update that assigns an application already in another
	// profile fails with an *APIError whose StatusCode is 409.
	APIAbuse interface {
		APIAbuseProfileCreate(clientID int, params *APIAbuseProfileParams) (*APIAbuseProfile, error)
		APIAbuseProfileRead(clientID, profileID int) (*APIAbuseProfile, error)
		APIAbuseProfileUpdate(clientID, profileID int, params *APIAbuseProfileParams) error
		APIAbuseProfileDelete(clientID, profileID int) error
	}

	// APIAbuseProfileParams is the writable part of a profile. Create and update
	// both send the whole profile: the update replaces it.
	APIAbuseProfileParams struct {
		Name                  string                  `json:"name"`
		Description           string                  `json:"description"`
		Types                 []APIAbuseBotTypeConfig `json:"types"`
		Applications          []int                   `json:"applications"`
		IgnoreBadUACategories []string                `json:"ignore_bad_ua_categories,omitempty"`
		Enabled               bool                    `json:"enabled"`
		GroupingEnabled       bool                    `json:"grouping_enabled"`
	}

	// APIAbuseBotTypeConfig configures one bot type of a profile. An empty
	// ResponseAction and a zero BlockTime are omitted, so the API applies its
	// defaults (black, 60 minutes).
	APIAbuseBotTypeConfig struct {
		BotType        string `json:"bot_type"`
		Sensitivity    string `json:"sensitivity"`
		ResponseAction string `json:"response_action,omitempty"`
		BlockTime      int    `json:"block_time,omitempty"`
	}

	// APIAbuseProfile is a profile as the API returns it. The API returns Types
	// sorted by bot type, and Applications and IgnoreBadUACategories
	// deduplicated and sorted.
	APIAbuseProfile struct {
		ID                      int                     `json:"id"`
		ClientID                int                     `json:"client_id"`
		ClientUUID              string                  `json:"client_uuid"`
		Name                    string                  `json:"name"`
		Description             string                  `json:"description"`
		Types                   []APIAbuseBotTypeConfig `json:"types"`
		Applications            []int                   `json:"applications"`
		IgnoreBadUACategories   []string                `json:"ignore_bad_ua_categories"`
		Enabled                 bool                    `json:"enabled"`
		GroupingEnabled         bool                    `json:"grouping_enabled"`
		IsSubscriptionActive    bool                    `json:"is_subscription_active"`
		TrafficProcessingStatus string                  `json:"traffic_processing_status"`
	}

	apiAbuseProfileRequest struct {
		Profile *APIAbuseProfileParams `json:"profile"`
	}

	apiAbuseProfileResponse struct {
		Status int              `json:"status"`
		Body   *APIAbuseProfile `json:"body"`
	}
)

// ErrAPIAbuseProfileNotFound is returned by APIAbuseProfileRead for a profile
// that does not exist or was deleted.
var ErrAPIAbuseProfileNotFound = errors.New("API Abuse Prevention profile not found")

// APIAbuseProfileCreate creates a profile and returns it with its ID.
func (api *api) APIAbuseProfileCreate(clientID int, params *APIAbuseProfileParams) (*APIAbuseProfile, error) {
	uri := fmt.Sprintf("/v2/antibot/api/%d/profile", clientID)
	respBody, err := api.makeRequest("POST", uri, "api_abuse_profile", apiAbuseProfileRequest{Profile: params}, nil)
	if err != nil {
		return nil, fmt.Errorf("APIAbuseProfileCreate: failed to make request - %w", err)
	}
	var resp apiAbuseProfileResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("APIAbuseProfileCreate: failed to parse response - %w", err)
	}
	if resp.Body == nil || resp.Body.ID == 0 {
		return nil, fmt.Errorf("APIAbuseProfileCreate: response has no profile ID: %s", respBody)
	}
	return resp.Body, nil
}

// APIAbuseProfileRead returns a profile, or ErrAPIAbuseProfileNotFound when it
// does not exist: the API answers a missing or deleted ID with 200 and an empty
// object.
func (api *api) APIAbuseProfileRead(clientID, profileID int) (*APIAbuseProfile, error) {
	uri := fmt.Sprintf("/v2/antibot/api/%d/profile/%d", clientID, profileID)
	respBody, err := api.makeRequest("GET", uri, "api_abuse_profile", nil, nil)
	if err != nil {
		return nil, fmt.Errorf("APIAbuseProfileRead: failed to make request - %w", err)
	}
	var resp apiAbuseProfileResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("APIAbuseProfileRead: failed to parse response - %w", err)
	}
	if resp.Body == nil || resp.Body.ID == 0 {
		return nil, fmt.Errorf("APIAbuseProfileRead: %w", ErrAPIAbuseProfileNotFound)
	}
	return resp.Body, nil
}

// APIAbuseProfileUpdate replaces a profile with params (PUT). The API reports
// success for a deleted ID too, so a caller that needs to know reads the
// profile back.
func (api *api) APIAbuseProfileUpdate(clientID, profileID int, params *APIAbuseProfileParams) error {
	uri := fmt.Sprintf("/v2/antibot/api/%d/profile/%d", clientID, profileID)
	if _, err := api.makeRequest("PUT", uri, "api_abuse_profile", apiAbuseProfileRequest{Profile: params}, nil); err != nil {
		return fmt.Errorf("APIAbuseProfileUpdate: failed to make request - %w", err)
	}
	return nil
}

// APIAbuseProfileDelete deletes a profile. Deleting a missing profile succeeds.
func (api *api) APIAbuseProfileDelete(clientID, profileID int) error {
	uri := fmt.Sprintf("/v2/antibot/api/%d/profile/%d", clientID, profileID)
	if _, err := api.makeRequest("DELETE", uri, "api_abuse_profile", nil, nil); err != nil {
		return fmt.Errorf("APIAbuseProfileDelete: failed to make request - %w", err)
	}
	return nil
}
