package gateway_test

import (
	"net/http"
	"strconv"
	"testing"
)

func TestWorkflowCreateAcceptsAndReturnsNameAndDescription(t *testing.T) {
	e := newAutoEnv(t)
	token := e.workflowOwnerToken(t)
	source := e.channelWithID(t, 7001)
	rec := e.call(t, token, http.MethodPost, autoAPI+"/workflows",
		autoJSON(t, map[string]any{
			"managed_channel_id": source,
			"name":               "  News workflow  ",
			"description":        "  Publish the daily brief  ",
			"enabled":            false,
			"destinations":       []any{},
		}))
	autoCreated(t, rec)

	var response struct {
		Workflow struct {
			ID          int64  `json:"id"`
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"workflow"`
	}
	autoDecode(t, rec, &response)
	if response.Workflow.Name != "News workflow" ||
		response.Workflow.Description != "Publish the daily brief" {
		t.Fatalf("workflow metadata = (%q, %q)",
			response.Workflow.Name, response.Workflow.Description)
	}

	rec = e.call(t, token, http.MethodGet,
		autoAPI+"/workflows/"+strconv.FormatInt(response.Workflow.ID, 10), "")
	autoOK(t, rec)
	var detail struct {
		Workflow struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"workflow"`
	}
	autoDecode(t, rec, &detail)
	if detail.Workflow.Name != "News workflow" ||
		detail.Workflow.Description != "Publish the daily brief" {
		t.Fatalf("detail metadata = (%q, %q)",
			detail.Workflow.Name, detail.Workflow.Description)
	}

	rec = e.call(t, token, http.MethodGet, autoAPI+"/workflows", "")
	autoOK(t, rec)
	var list struct {
		Workflows []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"workflows"`
	}
	autoDecode(t, rec, &list)
	if len(list.Workflows) != 1 ||
		list.Workflows[0].Name != "News workflow" ||
		list.Workflows[0].Description != "Publish the daily brief" {
		t.Fatalf("list metadata = %+v", list.Workflows)
	}
}

func TestWorkflowCreateRejectsAWhitespaceOnlyName(t *testing.T) {
	e := newAutoEnv(t)
	source := e.channelWithID(t, 7001)
	rec := e.call(t, e.workflowOwnerToken(t), http.MethodPost, autoAPI+"/workflows",
		autoJSON(t, map[string]any{
			"managed_channel_id": source,
			"name":               " \t ",
			"enabled":            false,
			"destinations":       []any{},
		}))
	autoFail(t, rec, http.StatusBadRequest, "invalid_input")
}

func TestWorkflowCreateDefaultsToEnabledWhenItCanPublish(t *testing.T) {
	e := newAutoEnv(t)
	source := e.channelWithID(t, 7001)
	e.channelWithID(t, 7002)
	rec := e.call(t, e.workflowOwnerToken(t), http.MethodPost, autoAPI+"/workflows",
		autoJSON(t, map[string]any{
			"managed_channel_id": source,
			"name":               "Daily brief",
			"destinations": []any{map[string]any{
				"destination_type": "telegram",
				"account_id":       e.accountID,
				"client_key":       "official",
				"channel_id":       7002,
				"position":         0,
			}},
		}))
	autoCreated(t, rec)

	var response struct {
		Workflow struct {
			Enabled bool `json:"enabled"`
		} `json:"workflow"`
	}
	autoDecode(t, rec, &response)
	if !response.Workflow.Enabled {
		t.Fatal("a new workflow with an active destination was not enabled by default")
	}
}
