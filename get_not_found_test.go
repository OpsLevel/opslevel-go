package opslevel_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ol "github.com/opslevel/opslevel-go/v2026"
	"github.com/rocktavious/autopilot/v2023"
)

// getterCase calls one Get function and names the account field its query reads.
type getterCase struct {
	name  string
	field string
	get   func(client *ol.Client) error
}

const missingId = "Z2lkOi8vb3BzbGV2ZWwvTWlzc2luZy8x"

var notFoundGetters = []getterCase{
	{"GetCampaign", "campaign", func(c *ol.Client) error { _, err := c.GetCampaign(missingId); return err }},
	{"GetCategory", "category", func(c *ol.Client) error { _, err := c.GetCategory(missingId); return err }},
	{"GetCheck", "check", func(c *ol.Client) error { _, err := c.GetCheck(missingId); return err }},
	{"GetFilter", "filter", func(c *ol.Client) error { _, err := c.GetFilter(missingId); return err }},
	{"GetInfrastructure", "infrastructureResource", func(c *ol.Client) error { _, err := c.GetInfrastructure(missingId); return err }},
	{"GetIntegration", "integration", func(c *ol.Client) error { _, err := c.GetIntegration(missingId); return err }},
	{"GetLevel", "level", func(c *ol.Client) error { _, err := c.GetLevel(missingId); return err }},
	{"GetPropertyDefinition", "propertyDefinition", func(c *ol.Client) error { _, err := c.GetPropertyDefinition(missingId); return err }},
	{"GetTeamPropertyDefinition", "teamPropertyDefinition", func(c *ol.Client) error { _, err := c.GetTeamPropertyDefinition(missingId); return err }},
	{"GetScorecard", "scorecard", func(c *ol.Client) error { _, err := c.GetScorecard(missingId); return err }},
}

func clientFor(t *testing.T, status int, body string) *ol.Client {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	return ol.NewGQLClient(ol.SetAPIToken("x"), ol.SetMaxRetries(0), ol.SetURL(server.URL))
}

// A deleted object comes back as a successful query with a null result. Callers
// such as the Terraform provider use IsOpsLevelApiError to tell this apart from a
// failed request, so they can drop the object from state.
func TestGetReportsDeletedObjectAsApiError(t *testing.T) {
	for _, tc := range notFoundGetters {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			client := clientFor(t, http.StatusOK, fmt.Sprintf(`{"data": {"account": {"%s": null}}}`, tc.field))
			// Act
			err := tc.get(client)
			// Assert
			autopilot.Assert(t, err != nil, "a deleted object should return an error")
			autopilot.Assert(t, ol.IsOpsLevelApiError(err), "a deleted object should be an OpsLevel API error, got %T: %v", err, err)
		})
	}
}

// A failed request also leaves the result empty, but says nothing about whether
// the object exists. It must not look like a deleted object.
func TestGetDoesNotReportRequestErrorAsNotFound(t *testing.T) {
	for _, tc := range notFoundGetters {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			client := clientFor(t, http.StatusInternalServerError, `boom`)
			// Act
			err := tc.get(client)
			// Assert
			autopilot.Assert(t, err != nil, "a failed request should return an error")
			autopilot.Assert(t, !strings.Contains(err.Error(), "not found"), "request error was reported as not found: %v", err)
			autopilot.Assert(t, !ol.IsOpsLevelApiError(err), "request error was reported as an OpsLevel API error: %v", err)
		})
	}
}
