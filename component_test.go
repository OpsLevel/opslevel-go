package opslevel_test

import (
	"testing"

	ol "github.com/opslevel/opslevel-go/v2026"
	"github.com/rocktavious/autopilot/v2023"
)

func TestComponentTypeCreate(t *testing.T) {
	// Arrange
	input := autopilot.Register[ol.ComponentTypeInput]("component_type_create_input",
		ol.ComponentTypeInput{
			Alias:       ol.RefOf("example"),
			Category:    ol.RefOf("infrastructure"),
			Name:        ol.RefOf("Example"),
			Description: ol.RefOf("Example Description"),
			Properties:  &[]ol.ComponentTypePropertyDefinitionInput{},
			OwnerRelationship: &ol.OwnerRelationshipInput{
				ManagementRules: &[]ol.ManagementRuleInput{
					{
						Operator:              ol.RelationshipDefinitionManagementRuleOperatorEquals,
						SourceProperty:        "tag_key_eq:owner",
						SourcePropertyBuiltin: true,
						TargetProperty:        "name",
						TargetPropertyBuiltin: true,
						TargetType:            ol.NewNullableFrom("team"),
					},
				},
			},
		})

	testRequest := autopilot.NewTestRequest(
		`mutation ComponentTypeCreate($input:ComponentTypeInput!){componentTypeCreate(input:$input){componentType{{ template "component_type_graphql" }},errors{message,path}}}`,
		`{"input": {"alias": "example", "category": "infrastructure", "name": "Example", "description": "Example Description", "properties": [], "ownerRelationship": {"managementRules": [{"operator": "EQUALS", "sourceProperty": "tag_key_eq:owner", "sourcePropertyBuiltin": true, "targetProperty": "name", "targetPropertyBuiltin": true, "targetType": "team"}]} }}`,
		`{"data": {"componentTypeCreate": {"componentType": {{ template "component_type_1_response" }} }}}`,
	)

	client := BestTestClient(t, "ComponentType/create", testRequest)
	// Act
	result, err := client.CreateComponentType(input)
	// Assert
	autopilot.Ok(t, err)
	autopilot.Equals(t, id1, result.Id)
	autopilot.Equals(t, "infrastructure", result.Category)
}

// A component type input without a category must omit the field entirely, so that
// accounts where the backend does not expose `category` are unaffected.
func TestComponentTypeCreateWithoutCategory(t *testing.T) {
	// Arrange
	input := autopilot.Register[ol.ComponentTypeInput]("component_type_create_input_no_category",
		ol.ComponentTypeInput{
			Alias:      ol.RefOf("example"),
			Name:       ol.RefOf("Example"),
			Properties: &[]ol.ComponentTypePropertyDefinitionInput{},
		})

	testRequest := autopilot.NewTestRequest(
		`mutation ComponentTypeCreate($input:ComponentTypeInput!){componentTypeCreate(input:$input){componentType{{ template "component_type_graphql" }},errors{message,path}}}`,
		`{"input": {"alias": "example", "name": "Example", "properties": [] }}`,
		`{"data": {"componentTypeCreate": {"componentType": {{ template "component_type_2_response" }} }}}`,
	)

	client := BestTestClient(t, "ComponentType/create_without_category", testRequest)
	// Act
	result, err := client.CreateComponentType(input)
	// Assert
	autopilot.Ok(t, err)
	autopilot.Equals(t, id2, result.Id)
}

func TestComponentTypeGet(t *testing.T) {
	// Arrange
	testRequest := autopilot.NewTestRequest(
		`query ComponentTypeGet($input:IdentifierInput!){account{componentType(input: $input){{ template "component_type_graphql" }}}}`,
		`{"input": { {{ template "id1" }} }}`,
		`{"data": {"account": {"componentType": {{ template "component_type_1_response" }} }}}`,
	)

	client := BestTestClient(t, "ComponentType/get", testRequest)
	// Act
	result, err := client.GetComponentType(string(id1))
	// Assert
	autopilot.Ok(t, err)
	autopilot.Equals(t, id1, result.Id)
	autopilot.Equals(t, "infrastructure", result.Category)
}

func TestComponentTypeGetMissing(t *testing.T) {
	// Arrange
	testRequest := autopilot.NewTestRequest(
		`query ComponentTypeGet($input:IdentifierInput!){account{componentType(input: $input){{ template "component_type_graphql" }}}}`,
		`{"input": { {{ template "id1" }} }}`,
		`{"errors": [{"message": "Type with id '{{ template "id1_string" }}' does not exist on this account", "locations": [{"line": 1, "column": 57}], "path": ["account", "componentType"]}], "data": {"account": {"componentType": null}}}`,
	)
	client := BestTestClient(t, "ComponentType/get_missing", testRequest)
	// Act
	_, err := client.GetComponentType(string(id1))
	// Assert
	autopilot.Assert(t, err != nil, "This test should throw an error.")
	autopilot.Equals(t, true, ol.IsOpsLevelApiError(err))
}

func TestComponentTypeList(t *testing.T) {
	// Arrange
	testRequestOne := autopilot.NewTestRequest(
		`query ComponentTypeList($after:String!$first:Int!){account{componentTypes(after: $after, first: $first){nodes{{ template "component_type_graphql" }},pageInfo{hasNextPage,hasPreviousPage,startCursor,endCursor}}}}`,
		`{{ template "pagination_initial_query_variables" }}`,
		`{ "data": { "account": { "componentTypes": { "nodes": [ {{ template "component_type_1_response" }}, {{ template "component_type_2_response" }} ], {{ template "pagination_initial_pageInfo_response" }} }}}}`,
	)
	testRequestTwo := autopilot.NewTestRequest(
		`query ComponentTypeList($after:String!$first:Int!){account{componentTypes(after: $after, first: $first){nodes{{ template "component_type_graphql" }},pageInfo{hasNextPage,hasPreviousPage,startCursor,endCursor}}}}`,
		`{{ template "pagination_second_query_variables" }}`,
		`{ "data": { "account": { "componentTypes": { "nodes": [ {{ template "component_type_3_response" }} ], {{ template "pagination_second_pageInfo_response" }} }}}}`,
	)
	requests := []autopilot.TestRequest{testRequestOne, testRequestTwo}

	client := BestTestClient(t, "ComponentType/list", requests...)
	// Act
	response, err := client.ListComponentTypes(nil)
	result := response.Nodes
	// Assert
	autopilot.Ok(t, err)
	autopilot.Equals(t, 3, response.TotalCount)
	autopilot.Equals(t, "Example1", result[0].Name)
	autopilot.Equals(t, "Example2", result[1].Name)
	autopilot.Equals(t, "Example3", result[2].Name)
	autopilot.Equals(t, "infrastructure", result[0].Category)
	autopilot.Equals(t, "default", result[1].Category)
	autopilot.Equals(t, "default", result[2].Category)
}

func TestComponentTypeUpdate(t *testing.T) {
	// Arrange
	input := autopilot.Register[ol.ComponentTypeInput]("component_type_update_input",
		ol.ComponentTypeInput{
			Alias:       ol.RefOf("example"),
			Category:    ol.RefOf("infrastructure"),
			Name:        ol.RefOf("Example"),
			Description: ol.RefOf("Example Description"),
			Properties:  &[]ol.ComponentTypePropertyDefinitionInput{},
			OwnerRelationship: &ol.OwnerRelationshipInput{
				ManagementRules: &[]ol.ManagementRuleInput{
					{
						Operator:              ol.RelationshipDefinitionManagementRuleOperatorEquals,
						SourceProperty:        "tag_key_eq:owner",
						SourcePropertyBuiltin: true,
						TargetProperty:        "name",
						TargetPropertyBuiltin: true,
						TargetType:            ol.NewNullableFrom("team"),
					},
				},
			},
		})

	testRequest := autopilot.NewTestRequest(
		`mutation ComponentTypeUpdate($input:ComponentTypeInput!$target:IdentifierInput!){componentTypeUpdate(componentType:$target,input:$input){componentType{{ template "component_type_graphql" }},errors{message,path}}}`,
		`{"input": {"alias": "example", "category": "infrastructure", "name": "Example", "description": "Example Description", "properties": [], "ownerRelationship": {"managementRules": [{"operator": "EQUALS", "sourceProperty": "tag_key_eq:owner", "sourcePropertyBuiltin": true, "targetProperty": "name", "targetPropertyBuiltin": true, "targetType": "team"}]}}, "target": { {{ template "id1" }} }}`,
		`{"data": {"componentTypeUpdate": {"componentType": {{ template "component_type_1_response" }} }}}`,
	)

	client := BestTestClient(t, "ComponentType/update", testRequest)
	// Act
	result, err := client.UpdateComponentType(string(id1), input)
	// Assert
	autopilot.Ok(t, err)
	autopilot.Equals(t, id1, result.Id)
	autopilot.Equals(t, "infrastructure", result.Category)
}

// Patching only the category must leave the rest of the component type untouched, which
// is how existing types get adopted into the infrastructure catalog without a recreate.
func TestComponentTypeUpdateCategoryOnly(t *testing.T) {
	// Arrange
	input := autopilot.Register[ol.ComponentTypeInput]("component_type_update_category_only_input",
		ol.ComponentTypeInput{
			Category: ol.RefOf("infrastructure"),
		})

	testRequest := autopilot.NewTestRequest(
		`mutation ComponentTypeUpdate($input:ComponentTypeInput!$target:IdentifierInput!){componentTypeUpdate(componentType:$target,input:$input){componentType{{ template "component_type_graphql" }},errors{message,path}}}`,
		`{"input": {"category": "infrastructure"}, "target": { {{ template "id1" }} }}`,
		`{"data": {"componentTypeUpdate": {"componentType": {{ template "component_type_1_response" }} }}}`,
	)

	client := BestTestClient(t, "ComponentType/update_category_only", testRequest)
	// Act
	result, err := client.UpdateComponentType(string(id1), input)
	// Assert
	autopilot.Ok(t, err)
	autopilot.Equals(t, id1, result.Id)
	autopilot.Equals(t, "infrastructure", result.Category)
}

func TestComponentTypeDelete(t *testing.T) {
	// Arrange
	testRequest := autopilot.NewTestRequest(
		`mutation ComponentTypeDelete($target:IdentifierInput!){componentTypeDelete(resource:$target){errors{message,path}}}`,
		`{"target": { {{ template "id1" }} }}`,
		`{"data": {"componentTypeDelete": {"errors": [] }}}`,
	)

	client := BestTestClient(t, "ComponentType/delete", testRequest)
	// Act
	err := client.DeleteComponentType(string(id1))
	// Assert
	autopilot.Ok(t, err)
}
