package wallarm

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const apiAbuseProfileJSON = `{"client_uuid":"8d80c423-4801-4927-894c-2f1f0311d107","id":56740,"client_id":8649,` +
	`"name":"bots","description":"","types":[{"bot_type":"api_abuse","response_action":"monitoring","block_time":60,"sensitivity":"safe"}],` +
	`"applications":[-1],"ignore_bad_ua_categories":[],"enabled":false,"grouping_enabled":false,` +
	`"is_subscription_active":true,"traffic_processing_status":"awaiting_analysis"}`

func TestAPIAbuseProfileCreate(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/v2/antibot/api/8649/profile", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		body, _ := io.ReadAll(r.Body)
		assert.JSONEq(t, `{"profile":{"name":"bots","description":"","types":[{"bot_type":"api_abuse","sensitivity":"safe","response_action":"monitoring"}],`+
			`"applications":[-1],"enabled":false,"grouping_enabled":false}}`, string(body))
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, `{"status":201,"body":%s}`, apiAbuseProfileJSON)
	})

	res, err := client.APIAbuseProfileCreate(8649, &APIAbuseProfileParams{
		Name:         "bots",
		Types:        []APIAbuseBotTypeConfig{{BotType: "api_abuse", Sensitivity: "safe", ResponseAction: "monitoring"}},
		Applications: []int{-1},
	})
	require.NoError(t, err)
	assert.Equal(t, 56740, res.ID)
	assert.Equal(t, []APIAbuseBotTypeConfig{{BotType: "api_abuse", Sensitivity: "safe", ResponseAction: "monitoring", BlockTime: 60}}, res.Types)
	assert.Equal(t, "awaiting_analysis", res.TrafficProcessingStatus)
}

func TestAPIAbuseProfileCreate_Conflict(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/v2/antibot/api/8649/profile", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusConflict)
		fmt.Fprint(w, `{"status":409,"body":{"error":{"message":"can not create profile, one or more applications already have associated profiles",`+
			`"details":{"conflicts":[{"profile_id":56741,"applications":[-1]}]}}}}`)
	})

	_, err := client.APIAbuseProfileCreate(8649, &APIAbuseProfileParams{Applications: []int{-1}})
	var apiErr *APIError
	require.True(t, errors.As(err, &apiErr))
	assert.Equal(t, http.StatusConflict, apiErr.StatusCode)
	assert.Contains(t, apiErr.Body, `"profile_id":56741`)
}

func TestAPIAbuseProfileRead(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/v2/antibot/api/8649/profile/56740", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		w.Header().Set("content-type", "application/json")
		fmt.Fprintf(w, `{"status":200,"body":%s}`, apiAbuseProfileJSON)
	})

	res, err := client.APIAbuseProfileRead(8649, 56740)
	require.NoError(t, err)
	assert.Equal(t, "bots", res.Name)
	assert.Equal(t, []int{-1}, res.Applications)
	assert.Equal(t, []string{}, res.IgnoreBadUACategories)
}

func TestAPIAbuseProfileRead_NotFound(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/v2/antibot/api/8649/profile/56740", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		fmt.Fprint(w, `{"status":200,"body":{}}`)
	})

	_, err := client.APIAbuseProfileRead(8649, 56740)
	assert.True(t, errors.Is(err, ErrAPIAbuseProfileNotFound))
}

func TestAPIAbuseProfileUpdate(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/v2/antibot/api/8649/profile/56740", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "PUT", r.Method)
		body, _ := io.ReadAll(r.Body)
		assert.JSONEq(t, `{"profile":{"name":"bots","description":"d","types":[{"bot_type":"scraping","sensitivity":"normal","response_action":"black","block_time":120}],`+
			`"applications":[-1,7],"ignore_bad_ua_categories":["crawler"],"enabled":true,"grouping_enabled":true}}`, string(body))
		w.Header().Set("content-type", "application/json")
		fmt.Fprint(w, `{"status":200,"body":null}`)
	})

	err := client.APIAbuseProfileUpdate(8649, 56740, &APIAbuseProfileParams{
		Name:                  "bots",
		Description:           "d",
		Types:                 []APIAbuseBotTypeConfig{{BotType: "scraping", Sensitivity: "normal", ResponseAction: "black", BlockTime: 120}},
		Applications:          []int{-1, 7},
		IgnoreBadUACategories: []string{"crawler"},
		Enabled:               true,
		GroupingEnabled:       true,
	})
	assert.NoError(t, err)
}

func TestAPIAbuseProfileDelete(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/v2/antibot/api/8649/profile/56740", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "DELETE", r.Method)
		w.Header().Set("content-type", "application/json")
		fmt.Fprint(w, `{"status":200,"body":null}`)
	})

	assert.NoError(t, client.APIAbuseProfileDelete(8649, 56740))
}

func TestIPListCreate_APIAbuseExceptions(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/v1/blocklist/clients/8649/access_rules", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		body, _ := io.ReadAll(r.Body)
		assert.Contains(t, string(body), `"list":"api_abuse_exceptions"`)
		w.Header().Set("content-type", "application/json")
		fmt.Fprint(w, `{"group_ids":[100874257],"status":200}`)
	})

	err := client.IPListCreate(8649, AccessRuleCreateRequest{
		List:           APIAbuseExceptionsType,
		ApplicationIDs: []int{0},
		Rules:          []AccessRuleEntry{{RulesType: "subnet", Values: []string{"192.0.2.1/32"}}},
	})
	assert.NoError(t, err)
}
