package opslevel

type ServicePropertyCheckFragment struct {
	Property            ServicePropertyTypeEnum `graphql:"serviceProperty"`        // The property of the service that the check will verify.
	PropertyDefinition  *PropertyDefinition     `graphql:"propertyDefinition"`     // The definition of a property. Null when the check applies to every component type with the property.
	PropertyDefinitions []PropertyDefinitionId  `graphql:"propertyDefinitions"`    // Every definition the check applies to, one per component type. Null for built-in properties.
	ComponentType       *ComponentTypeId        `graphql:"componentType"`          // The component type the check is limited to. Null when it applies to every component type with the property.
	Predicate           *Predicate              `graphql:"propertyValuePredicate"` // The condition that should be satisfied by the service property value.
}

func (client *Client) CreateCheckServiceProperty(input CheckServicePropertyCreateInput) (*Check, error) {
	var m struct {
		Payload CheckResponsePayload `graphql:"checkServicePropertyCreate(input: $input)"`
	}
	v := PayloadVariables{
		"input": input,
	}
	err := client.Mutate(&m, v, WithName("CheckServicePropertyCreate"))
	return &m.Payload.Check, HandleErrors(err, m.Payload.Errors)
}

func (client *Client) UpdateCheckServiceProperty(input CheckServicePropertyUpdateInput) (*Check, error) {
	var m struct {
		Payload CheckResponsePayload `graphql:"checkServicePropertyUpdate(input: $input)"`
	}
	v := PayloadVariables{
		"input": input,
	}
	err := client.Mutate(&m, v, WithName("CheckServicePropertyUpdate"))
	return &m.Payload.Check, HandleErrors(err, m.Payload.Errors)
}
