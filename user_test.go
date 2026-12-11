package opslevel_test

import (
	"testing"

	ol "github.com/opslevel/opslevel-go/v2026"
	"github.com/rocktavious/autopilot/v2023"
)

func TestInviteUser(t *testing.T) {
	// Arrange
	testRequest := autopilot.NewTestRequest(
		`mutation UserInvite($email:String!$forceSendInvite:Boolean$input:UserInput!){userInvite(email: $email input: $input, forceSendInvite: $forceSendInvite){user{id,email,name,contacts{address,displayName,displayType,externalId,id,isDefault,type},htmlUrl,provisionedBy,role,tags{nodes{id,key,value},{{ template "pagination_request" }}},teams{nodes{alias,id},{{ template "pagination_request" }}}},errors{message,path}}}`,
		`{"email": "kyle@opslevel.com", "input": { "name": "Kyle Rockman", "skipWelcomeEmail": false }, "forceSendInvite": true}`,
		`{"data": { "userInvite": { "user": {{ template "user_1" }}, "errors": [] }}}`,
	)

	client := BestTestClient(t, "user/invite", testRequest)
	userInput := ol.UserInput{
		Name:             ol.RefOf("Kyle Rockman"),
		SkipWelcomeEmail: ol.RefOf(false),
	}
	// Act
	result, err := client.InviteUser("kyle@opslevel.com", userInput, true)
	// Assert
	autopilot.Ok(t, err)
	autopilot.Equals(t, id1, result.Id)
	autopilot.Equals(t, "Kyle Rockman", result.Name)
	autopilot.Equals(t, ol.UserRoleUser, result.Role)
}

func TestInviteUserSkipSendInvite(t *testing.T) {
	// Arrange
	testRequest := autopilot.NewTestRequest(
		`mutation UserInvite($email:String!$forceSendInvite:Boolean$input:UserInput!){userInvite(email: $email input: $input, forceSendInvite: $forceSendInvite){user{id,email,name,contacts{address,displayName,displayType,externalId,id,isDefault,type},htmlUrl,provisionedBy,role,tags{nodes{id,key,value},{{ template "pagination_request" }}},teams{nodes{alias,id},{{ template "pagination_request" }}}},errors{message,path}}}`,
		`{"email": "kyle@opslevel.com", "input": { "name": "Kyle Rockman", "role": "team_member", "skipWelcomeEmail": false }, "forceSendInvite": false}`,
		`{"data": { "userInvite": { "user": { {{ template "user_id_email_1" }}, "name": "Kyle Rockman", "role": "team_member" }, "errors": [] }}}`,
	)

	client := BestTestClient(t, "user/invite_skip_send_invite", testRequest)
	userInput := ol.UserInput{
		Name:             ol.RefOf("Kyle Rockman"),
		Role:             &ol.UserRoleTeamMember,
		SkipWelcomeEmail: ol.RefOf(false),
	}
	// Act
	result, err := client.InviteUser("kyle@opslevel.com", userInput, false)
	// Assert
	autopilot.Ok(t, err)
	autopilot.Equals(t, id1, result.Id)
	autopilot.Equals(t, "Kyle Rockman", result.Name)
	autopilot.Equals(t, ol.UserRoleTeamMember, result.Role)
}

func TestGetUser(t *testing.T) {
	// Arrange
	testRequest := autopilot.NewTestRequest(
		`query UserGet($input:UserIdentifierInput!){account{user(input: $input){id,email,name,contacts{address,displayName,displayType,externalId,id,isDefault,type},htmlUrl,provisionedBy,role,tags{nodes{id,key,value},{{ template "pagination_request" }}},teams{nodes{alias,id},{{ template "pagination_request" }}}}}}`,
		`{"input": { "email": "kyle@opslevel.com" }}`,
		`{"data": {"account": {"user": {{ template "user_1" }} }}}`,
	)

	client := BestTestClient(t, "user/get", testRequest)
	// Act
	result, err := client.GetUser("kyle@opslevel.com")
	// Assert
	autopilot.Ok(t, err)
	autopilot.Equals(t, id1, result.Id)
	autopilot.Equals(t, "Kyle Rockman", result.Name)
	autopilot.Equals(t, ol.UserRoleUser, result.Role)
}

func TestGetMissingUser(t *testing.T) {
	// Arrange
	testRequest := autopilot.NewTestRequest(
		`query UserGet($input:UserIdentifierInput!){account{user(input: $input){id,email,name,contacts{address,displayName,displayType,externalId,id,isDefault,type},htmlUrl,provisionedBy,role,tags{nodes{id,key,value},{{ template "pagination_request" }}},teams{nodes{alias,id},{{ template "pagination_request" }}}}}}`,
		`{"input": { {{ template "id1" }} }}`,
		`{"errors": [{"message": "[{input: \"User with id '{{ template "id1_string" }}' does not exist on this account\"}]", "locations": [{"line": 1, "column": 52}], "path": ["account", "user"]}], "data": {"account": {"user": null}}}`,
	)
	client := BestTestClient(t, "user/get_missing", testRequest)
	// Act
	_, err := client.GetUser(string(id1))
	// Assert
	autopilot.Assert(t, err != nil, "This test should throw an error.")
	autopilot.Equals(t, true, ol.IsOpsLevelApiError(err))
}

func TestGetUserTeams(t *testing.T) {
	// Arrange
	testRequestOne := autopilot.NewTestRequest(
		`query UserTeamsList($after:String!$first:Int!$user:ID!){account{user(id: $user){teams(after: $after, first: $first){nodes{alias,id},{{ template "pagination_request" }}}}}}`,
		`{ {{ template "first_page_variables" }}, "user": "{{ template "id1_string" }}" }`,
		`{ "data": { "account": { "user": { "teams": { "nodes": [ { {{ template "teamId_1" }} }, { {{ template "teamId_2" }} } ], {{ template "pagination_initial_pageInfo_response" }} }}}}}`,
	)
	testRequestTwo := autopilot.NewTestRequest(
		`query UserTeamsList($after:String!$first:Int!$user:ID!){account{user(id: $user){teams(after: $after, first: $first){nodes{alias,id},{{ template "pagination_request" }}}}}}`,
		`{ {{ template "second_page_variables" }}, "user": "{{ template "id1_string" }}" }`,
		`{ "data": { "account": { "user": { "teams": { "nodes": [ { {{ template "teamId_3"}} } ], {{ template "pagination_second_pageInfo_response" }} }}}}}`,
	)
	requests := []autopilot.TestRequest{testRequestOne, testRequestTwo}

	client := BestTestClient(t, "user/teams", requests...)
	// Act
	user := ol.User{
		UserId: ol.UserId{
			Id: id1,
		},
	}
	resp, err := user.Teams(client, nil)
	autopilot.Ok(t, err)
	result := resp.Nodes
	// Assert

	autopilot.Equals(t, 3, resp.TotalCount)
	autopilot.Equals(t, "example", result[0].Alias)
	autopilot.Equals(t, "example_3", result[2].Alias)
}

func TestListUser(t *testing.T) {
	// Arrange
	testRequestOne := autopilot.NewTestRequest(
		`query UserList($after:String!$filter:[UsersFilterInput!]$first:Int!){account{users(after: $after, first: $first, filter: $filter){nodes{id,email,name,contacts{address,displayName,displayType,externalId,id,isDefault,type},htmlUrl,provisionedBy,role,tags{nodes{id,key,value},{{ template "pagination_request" }}},teams{nodes{alias,id},{{ template "pagination_request" }}}},{{ template "pagination_request" }}}}}`,
		`{ "after": "", "filter": null, "first": 500 }`,
		`{ "data": { "account": { "users": { "nodes": [ {{ template "user_1" }}, {{ template "user_2" }} ], {{ template "pagination_initial_pageInfo_response" }} }}}}`,
	)
	testRequestTwo := autopilot.NewTestRequest(
		`query UserList($after:String!$filter:[UsersFilterInput!]$first:Int!){account{users(after: $after, first: $first, filter: $filter){nodes{id,email,name,contacts{address,displayName,displayType,externalId,id,isDefault,type},htmlUrl,provisionedBy,role,tags{nodes{id,key,value},{{ template "pagination_request" }}},teams{nodes{alias,id},{{ template "pagination_request" }}}},{{ template "pagination_request" }}}}}`,
		`{ "after": "OA", "filter": null, "first": 500 }`,
		`{ "data": { "account": { "users": { "nodes": [ {{ template "user_3" }} ], {{ template "pagination_second_pageInfo_response" }} }}}}`,
	)
	requests := []autopilot.TestRequest{testRequestOne, testRequestTwo}

	client := BestTestClient(t, "user/list", requests...)
	// Act
	response, err := client.ListUsers(nil)
	autopilot.Ok(t, err)
	result := response.Nodes
	// Assert

	autopilot.Equals(t, 3, response.TotalCount)
	autopilot.Equals(t, "Edgar Ochoa", result[1].Name)
	autopilot.Equals(t, ol.UserRoleAdmin, result[1].Role)
	autopilot.Equals(t, "Matthew Brahms", result[2].Name)
	autopilot.Equals(t, ol.UserRoleAdmin, result[2].Role)
}

func TestListUserOmitDeactivated(t *testing.T) {
	// Arrange
	testRequestOne := autopilot.NewTestRequest(
		`query UserList($after:String!$filter:[UsersFilterInput!]$first:Int!){account{users(after: $after, first: $first, filter: $filter){nodes{id,email,name,contacts{address,displayName,displayType,externalId,id,isDefault,type},htmlUrl,provisionedBy,role,tags{nodes{id,key,value},{{ template "pagination_request" }}},teams{nodes{alias,id},{{ template "pagination_request" }}}},{{ template "pagination_request" }}}}}`,
		`{ "after": "", "filter": [ {"key": "deactivated_at", "type": "equals"} ], "first": 500 }`,
		`{ "data": { "account": { "users": { "nodes": [ {{ template "user_1" }}, {{ template "user_2" }} ], {{ template "pagination_initial_pageInfo_response" }} }}}}`,
	)
	testRequestTwo := autopilot.NewTestRequest(
		`query UserList($after:String!$filter:[UsersFilterInput!]$first:Int!){account{users(after: $after, first: $first, filter: $filter){nodes{id,email,name,contacts{address,displayName,displayType,externalId,id,isDefault,type},htmlUrl,provisionedBy,role,tags{nodes{id,key,value},{{ template "pagination_request" }}},teams{nodes{alias,id},{{ template "pagination_request" }}}},{{ template "pagination_request" }}}}}`,
		`{ "after": "OA", "filter": [ {"key": "deactivated_at", "type": "equals"} ], "first": 500 }`,
		`{ "data": { "account": { "users": { "nodes": [], {{ template "pagination_second_pageInfo_response" }} }}}}`,
	)
	requests := []autopilot.TestRequest{testRequestOne, testRequestTwo}

	client := BestTestClient(t, "user/list_omit_deactivated", requests...)
	// Act
	payloadVars := client.InitialPageVariablesPointer().WithoutDeactivedUsers()

	response, err := client.ListUsers(payloadVars)
	autopilot.Ok(t, err)
	result := response.Nodes
	// Assert

	autopilot.Equals(t, 2, response.TotalCount)
	autopilot.Equals(t, 2, len(result))
	autopilot.Equals(t, "Edgar Ochoa", result[1].Name)
	autopilot.Equals(t, ol.UserRoleAdmin, result[1].Role)
}

func TestListUserPopulatesTagsAndTeams(t *testing.T) {
	// Arrange
	testRequest := autopilot.NewTestRequest(
		`query UserList($after:String!$filter:[UsersFilterInput!]$first:Int!){account{users(after: $after, first: $first, filter: $filter){nodes{id,email,name,contacts{address,displayName,displayType,externalId,id,isDefault,type},htmlUrl,provisionedBy,role,tags{nodes{id,key,value},{{ template "pagination_request" }}},teams{nodes{alias,id},{{ template "pagination_request" }}}},{{ template "pagination_request" }}}}}`,
		`{ "after": "", "filter": null, "first": 500 }`,
		`{ "data": { "account": { "users": { "nodes": [ {
          {{ template "user_id_email_1" }},
          "name": "Kyle Rockman",
          "contacts": [ {{ template "contact_1" }} ],
          "htmlUrl": "https://app.opslevel.com/users/kyle",
          "provisionedBy": "manual",
          "role": "user",
          "tags": {
            "nodes": [ { "id": "Z2lkOi8vb3BzbGV2ZWwvVGFnLzEwODIw", "key": "on-call", "value": "true" } ],
            {{ template "pagination_second_pageInfo_response" }}
          },
          "teams": {
            "nodes": [ { {{ template "teamId_1" }} } ],
            {{ template "pagination_second_pageInfo_response" }}
          }
        } ], {{ template "pagination_second_pageInfo_response" }} }}}}`,
	)

	client := BestTestClient(t, "user/list_with_tags_and_teams", testRequest)
	// Act
	response, err := client.ListUsers(nil)
	autopilot.Ok(t, err)
	// Assert
	autopilot.Equals(t, 1, response.TotalCount)
	user := response.Nodes[0]
	autopilot.Equals(t, "Kyle Rockman", user.Name)
	autopilot.Equals(t, 1, len(user.Tags.Nodes))
	autopilot.Equals(t, "on-call", user.Tags.Nodes[0].Key)
	autopilot.Equals(t, "true", user.Tags.Nodes[0].Value)
	autopilot.Equals(t, 1, len(user.TeamsConnection.Nodes))
	autopilot.Equals(t, "example", user.TeamsConnection.Nodes[0].Alias)
}

func TestListUserHydratesFirstPageInnerConnections(t *testing.T) {
	// Regression: a user on the first outer users page must have its inner
	// tag/team connections paginated when hasNextPage is true. Previously
	// Hydrate was only invoked for users merged from recursive list pages,
	// so power users on page 1 had their tags/teams silently truncated.
	listRequest := autopilot.NewTestRequest(
		`query UserList($after:String!$filter:[UsersFilterInput!]$first:Int!){account{users(after: $after, first: $first, filter: $filter){nodes{id,email,name,contacts{address,displayName,displayType,externalId,id,isDefault,type},htmlUrl,provisionedBy,role,tags{nodes{id,key,value},{{ template "pagination_request" }}},teams{nodes{alias,id},{{ template "pagination_request" }}}},{{ template "pagination_request" }}}}}`,
		`{ "after": "", "filter": null, "first": 500 }`,
		`{ "data": { "account": { "users": { "nodes": [ {
          {{ template "user_id_email_1" }},
          "name": "Kyle Rockman",
          "contacts": [ {{ template "contact_1" }} ],
          "htmlUrl": "https://app.opslevel.com/users/kyle",
          "provisionedBy": "manual",
          "role": "user",
          "tags": {
            "nodes": [ { "id": "Z2lkOi8vb3BzbGV2ZWwvVGFnLzEwODIw", "key": "on-call", "value": "true" } ],
            {{ template "pagination_initial_pageInfo_response" }}
          },
          "teams": {
            "nodes": [ { {{ template "teamId_1" }} } ],
            {{ template "pagination_second_pageInfo_response" }}
          }
        } ], {{ template "pagination_second_pageInfo_response" }} }}}}`,
	)
	tagsFollowup := autopilot.NewTestRequest(
		`query UserTagsList($after:String!$first:Int!$user:ID!){account{user(id: $user){tags(after: $after, first: $first){nodes{id,key,value},{{ template "pagination_request" }}}}}}`,
		`{ {{ template "second_page_variables" }}, "user": "{{ template "id1_string" }}" }`,
		`{ "data": { "account": { "user": { "tags": { "nodes": [ { "id": "Z2lkOi8vb3BzbGV2ZWwvVGFnLzEwODIx", "key": "team", "value": "platform" } ], {{ template "pagination_second_pageInfo_response" }} }}}}}`,
	)

	client := BestTestClient(t, "user/list_first_page_hydrates_inner", listRequest, tagsFollowup)
	response, err := client.ListUsers(nil)
	autopilot.Ok(t, err)
	autopilot.Equals(t, 1, response.TotalCount)
	user := response.Nodes[0]
	autopilot.Equals(t, 2, len(user.Tags.Nodes))
	autopilot.Equals(t, "on-call", user.Tags.Nodes[0].Key)
	autopilot.Equals(t, "team", user.Tags.Nodes[1].Key)
	autopilot.Equals(t, "platform", user.Tags.Nodes[1].Value)
}

func TestUpdateUser(t *testing.T) {
	// Arrange
	testRequest := autopilot.NewTestRequest(
		`mutation UserUpdate($input:UserInput!$user:UserIdentifierInput!){userUpdate(user: $user input: $input){user{id,email,name,contacts{address,displayName,displayType,externalId,id,isDefault,type},htmlUrl,provisionedBy,role,tags{nodes{id,key,value},{{ template "pagination_request" }}},teams{nodes{alias,id},{{ template "pagination_request" }}}},errors{message,path}}}`,
		`{"input": {"role": "admin", "skipWelcomeEmail": false }, "user": {"email": "kyle@opslevel.com" }}`,
		`{"data": {"userUpdate": {"user": {{ template "user_1_update" }}, "errors": [] }}}`,
	)

	client := BestTestClient(t, "user/update", testRequest)
	// Act
	result, err := client.UpdateUser("kyle@opslevel.com", ol.UserInput{
		Role:             &ol.UserRoleAdmin,
		SkipWelcomeEmail: ol.RefOf(false),
	})
	// Assert
	autopilot.Ok(t, err)
	autopilot.Equals(t, id1, result.Id)
	autopilot.Equals(t, "Kyle Rockman", result.Name)
	autopilot.Equals(t, ol.UserRoleAdmin, result.Role)
}

func TestDeleteUser(t *testing.T) {
	// Arrange
	testRequest := autopilot.NewTestRequest(
		`mutation UserDelete($user:UserIdentifierInput!){userDelete(user: $user){errors{message,path}}}`,
		`{"user": {"email": "kyle@opslevel.com" }}`,
		`{"data": {"userDelete": {"errors": [] }}}`,
	)

	client := BestTestClient(t, "user/delete", testRequest)
	// Act
	err := client.DeleteUser("kyle@opslevel.com")
	// Assert
	autopilot.Ok(t, err)
}

func TestDeleteUserDoesNotExist(t *testing.T) {
	// Arrange
	testRequest := autopilot.NewTestRequest(
		`mutation UserDelete($user:UserIdentifierInput!){userDelete(user: $user){errors{message,path}}}`,
		`{"user": {"email": "not-found@opslevel.com" }}`,
		`{"data": {"userDelete": {"errors": [{"message": "User with email 'not-found@opslevel.com' does not exist on this account", "path": ["user"] }] }}}`,
	)

	client := BestTestClient(t, "user/delete_not_found", testRequest)
	// Act
	err := client.DeleteUser("not-found@opslevel.com")
	// Assert
	autopilot.Equals(t, `OpsLevel API Errors:
	- 'user' User with email 'not-found@opslevel.com' does not exist on this account`,
		err.Error())
}

func TestGetUserTags(t *testing.T) {
	// Arrange
	testRequestOne := autopilot.NewTestRequest(
		`query UserTagsList($after:String!$first:Int!$user:ID!){account{user(id: $user){tags(after: $after, first: $first){nodes{id,key,value},{{ template "pagination_request" }}}}}}`,
		`{ {{ template "first_page_variables" }}, "user": "{{ template "id1_string" }}" }`,
		`{
        "data": {
          "account": {
            "user": {
              "tags": {
                "nodes": [
                  {
                    "id": "Z2lkOi8vb3BzbGV2ZWwvVGFnLzEwODIw",
                    "key": "user-tag-1",
                    "value": "user-value-1"
                  },
                  {
                    "id": "Z2lkOi8vb3BzbGV2ZWwvVGFnLzEwODIx",
                    "key": "user-tag-2",
                    "value": "user-value-2"
                  },
                  {
                    "id": "Z2lkOi8vb3BzbGV2ZWwvVGFnLzEwODIy",
                    "key": "db",
                    "value": "prod"
                  }
                ],
                {{ template "pagination_initial_pageInfo_response" }}
              }
            }
          }
        }
      }`,
	)
	testRequestTwo := autopilot.NewTestRequest(
		`query UserTagsList($after:String!$first:Int!$user:ID!){account{user(id: $user){tags(after: $after, first: $first){nodes{id,key,value},{{ template "pagination_request" }}}}}}`,
		`{ {{ template "second_page_variables" }}, "user": "{{ template "id1_string"}}" }`,
		`{
        "data": {
          "account": {
            "user": {
              "tags": {
                "nodes": [
                {
                  "id": "Z2lkOi8vb3BzbGV2ZWwvVGFnLzEwODIz",
                  "key": "captain",
                  "value": "tuna"
                }
                ],
                {{ template "pagination_second_pageInfo_response" }}
              }
          }
          }}}`,
	)
	requests := []autopilot.TestRequest{testRequestOne, testRequestTwo}

	client := BestTestClient(t, "user/tags", requests...)
	// Act
	user := ol.User{
		UserId: ol.UserId{
			Id: id1,
		},
	}
	resp, err := user.GetTags(client, nil)
	autopilot.Ok(t, err)
	result := resp.Nodes
	// Assert
	autopilot.Ok(t, err)
	autopilot.Equals(t, 4, resp.TotalCount)
	autopilot.Equals(t, "user-tag-1", result[0].Key)
	autopilot.Equals(t, "user-value-1", result[0].Value)
	autopilot.Equals(t, "user-tag-2", result[1].Key)
	autopilot.Equals(t, "user-value-2", result[1].Value)
	autopilot.Equals(t, "db", result[2].Key)
	autopilot.Equals(t, "prod", result[2].Value)
	autopilot.Equals(t, "captain", result[3].Key)
	autopilot.Equals(t, "tuna", result[3].Value)
}
