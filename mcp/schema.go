package mcp

import (
	"reflect"

	"github.com/google/jsonschema-go/jsonschema"
)

// sanitizedSchemaFor infers the JSON Schema for Out and replaces every
// unrestricted subschema with an explicit object-form equivalent. The inferrer
// emits the boolean schema `true` for Go `any` fields (e.g. syncedTo,
// swimLengthList); that is valid JSON Schema, but claude.ai and Claude Desktop
// only accept object-form schemas and reject the ENTIRE tool list over a single
// `true` — which breaks the connector's tools refresh.
func sanitizedSchemaFor[Out any]() *jsonschema.Schema {
	rt := reflect.TypeFor[Out]()
	// Mirror the SDK's inference: a pointer output derives its schema from the
	// element type.
	if rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}
	schema, err := jsonschema.ForType(rt, &jsonschema.ForOptions{})
	if err != nil {
		// Fall back to SDK inference; it will surface the same error on AddTool.
		return nil
	}
	sanitizeSchema(schema)
	return schema
}

// inputSchemaFor infers the JSON Schema for In (preserving `jsonschema:"..."`
// field descriptions) and applies optional constraints such as enums or bounds.
func inputSchemaFor[In any](customize func(*jsonschema.Schema)) *jsonschema.Schema {
	rt := reflect.TypeFor[In]()
	if rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}
	schema, err := jsonschema.ForType(rt, &jsonschema.ForOptions{})
	if err != nil {
		return nil
	}
	if customize != nil {
		customize(schema)
	}
	sanitizeSchema(schema)
	return schema
}

// setPropEnum constrains a string property to the listed values.
func setPropEnum(s *jsonschema.Schema, prop string, values ...any) {
	if s == nil || s.Properties == nil {
		return
	}
	if p, ok := s.Properties[prop]; ok && p != nil {
		p.Enum = values
	}
}

// setArrayPropEnum constrains the items of an array property to the listed values.
func setArrayPropEnum(s *jsonschema.Schema, prop string, values ...any) {
	if s == nil || s.Properties == nil {
		return
	}
	if p, ok := s.Properties[prop]; ok && p != nil && p.Items != nil {
		p.Items.Enum = values
	}
}

// anyValueSchema accepts any JSON value, expressed in object form so strict
// clients don't choke on the boolean shorthand `true`.
func anyValueSchema() *jsonschema.Schema {
	return &jsonschema.Schema{Types: []string{"null", "boolean", "number", "string", "array", "object"}}
}

func isUnrestrictedSchema(s *jsonschema.Schema) bool {
	return s != nil && reflect.DeepEqual(*s, jsonschema.Schema{})
}

// sanitizeSchema walks the schema tree and rewrites unrestricted subschemas
// into anyValueSchema. It covers the subschema slots the inferrer can populate.
func sanitizeSchema(s *jsonschema.Schema) {
	if s == nil {
		return
	}
	fix := func(sub **jsonschema.Schema) {
		if isUnrestrictedSchema(*sub) {
			*sub = anyValueSchema()
		} else {
			sanitizeSchema(*sub)
		}
	}
	for name, sub := range s.Properties {
		if isUnrestrictedSchema(sub) {
			s.Properties[name] = anyValueSchema()
		} else {
			sanitizeSchema(sub)
		}
	}
	for name, sub := range s.Defs {
		if isUnrestrictedSchema(sub) {
			s.Defs[name] = anyValueSchema()
		} else {
			sanitizeSchema(sub)
		}
	}
	fix(&s.Items)
	fix(&s.AdditionalProperties)
	for i := range s.ItemsArray {
		fix(&s.ItemsArray[i])
	}
	for i := range s.PrefixItems {
		fix(&s.PrefixItems[i])
	}
	for i := range s.AnyOf {
		fix(&s.AnyOf[i])
	}
	for i := range s.AllOf {
		fix(&s.AllOf[i])
	}
	for i := range s.OneOf {
		fix(&s.OneOf[i])
	}
}
