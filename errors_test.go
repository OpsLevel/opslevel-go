package opslevel_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/hasura/go-graphql-client"
	ol "github.com/opslevel/opslevel-go/v2026"
	"github.com/rocktavious/autopilot/v2023"
)

func TestHasAPIErrorsWorks(t *testing.T) {
	// Arrange
	errs := []ol.Error{
		{Message: "can't be blank", Path: []string{"resource", "id"}},
		{Message: "is not a valid input", Path: []string{"id"}},
	}
	// Act
	output := ol.HasAPIErrors(errs)
	// Assert
	autopilot.Equals(t, true, ol.ErrIs(output, ol.ErrorAPIError))
	autopilot.Equals(t, `OpsLevel API Errors:
	- 'resource.id' can't be blank
	- 'id' is not a valid input`,
		output.Error())
}

func TestHasAPIErrorsNoPath(t *testing.T) {
	// Arrange
	errs := []ol.Error{
		{Message: "can't be blank", Path: []string{"base"}},
		{Message: "is not a valid input", Path: []string{""}},
	}
	// Act
	output := ol.HasAPIErrors(errs)
	// Assert
	autopilot.Equals(t, true, ol.ErrIs(output, ol.ErrorAPIError))
	autopilot.Equals(t, `OpsLevel API Errors:
	- '' can't be blank
	- '' is not a valid input`,
		output.Error())
}

func TestIsResourceFoundError(t *testing.T) {
	// Arrange
	err1 := ol.NewClientError(ol.ErrorResourceNotFound, fmt.Errorf("resource 'Example' not found"))
	err2 := ol.NewClientError(ol.ErrorAPIError, fmt.Errorf("resource 'Example' not found"))
	// Act
	// Assert
	autopilot.Equals(t, true, ol.ErrIs(err1, ol.ErrorResourceNotFound))
	autopilot.Equals(t, false, ol.ErrIs(err2, ol.ErrorResourceNotFound))
}

func TestIsOpsLevelApiErrorSeesThroughWrapping(t *testing.T) {
	// Arrange
	apiErr := graphql.Errors{graphql.Error{
		Message: "Team with id 'x' does not exist on this account",
		Path:    []any{"account", "team"},
	}}
	// Act
	// Assert
	autopilot.Equals(t, true, ol.IsOpsLevelApiError(apiErr))
	autopilot.Equals(t, true, ol.IsOpsLevelApiError(ol.HandleErrors(apiErr, nil)))
	autopilot.Equals(t, true, ol.IsOpsLevelApiError(fmt.Errorf("read team: %w", apiErr)))
}

func TestIsOpsLevelApiErrorRejectsRequestErrors(t *testing.T) {
	// Arrange
	requestErr := errors.New("request failed with status 500")
	noPathErr := graphql.Errors{graphql.Error{Message: "decode failed"}}
	// Act
	// Assert
	autopilot.Equals(t, false, ol.IsOpsLevelApiError(nil))
	autopilot.Equals(t, false, ol.IsOpsLevelApiError(requestErr))
	autopilot.Equals(t, false, ol.IsOpsLevelApiError(ol.HandleErrors(requestErr, nil)))
	autopilot.Equals(t, false, ol.IsOpsLevelApiError(ol.HandleErrors(noPathErr, nil)))
}
