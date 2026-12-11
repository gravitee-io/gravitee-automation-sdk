// Copyright (C) 2015 The Gravitee team (http://gravitee.io)
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//         http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oapi-codegen/oapi-codegen/v2/pkg/codegen"
)

// The template's data describes the SDK side: a property's Go type is the SDK field's type. These functions turn it
// into the Terraform side, so the template only loops.
var templateFunctions = map[string]any{
	"snake":         snake,
	"tfValue":       tfValue,
	"tfAttrType":    tfAttrType,
	"toSDK":         toSDK,
	"fromSDK":       fromSDK,
	"terraformMark": terraformMark,
	"modelKind":     modelKind,
	"lcFirst":       lcFirst,
}

// Marks set with x-terraform in terraform/overlays.
const (
	// markSkip leaves a property out of the model.
	markSkip = "skip"
	// markManual leaves a schema's ToSDK and FromSDK, or a property's attr.Type and conversion lines, to be
	// hand-written; the generated code still calls them, so the build fails until they are.
	markManual = "manual"
)

// snake turns a JSON name into a Terraform attribute name, with a break before an upper-case letter that follows a
// lower-case letter or a digit: allowMultiJwtOauth2Subscriptions → allow_multi_jwt_oauth2_subscriptions.
func snake(name string) string {
	var b strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		if i > 0 && unicode.IsUpper(r) && (unicode.IsLower(runes[i-1]) || unicode.IsDigit(runes[i-1])) {
			b.WriteByte('_')
		}
		switch r = unicode.ToLower(r); {
		case r == '_' || unicode.IsLower(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	return b.String()
}

func lcFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// terraformMark reads x-terraform on a property or a type definition.
func terraformMark(v any) (string, error) {
	switch v := v.(type) {
	case codegen.Property:
		mark := extension(v.Extensions)
		// A $ref property also carries the extensions of the schema it points to: a mark on that schema is not
		// one on the property.
		if isRef(v.Schema) && mark == extension(v.Schema.OAPISchema.Extensions) {
			return "", nil
		}
		return mark, nil
	case codegen.TypeDefinition:
		if v.Schema.OAPISchema == nil {
			return "", nil
		}
		return extension(v.Schema.OAPISchema.Extensions), nil
	default:
		return "", fmt.Errorf("terraformMark: unexpected %T", v)
	}
}

func extension(extensions map[string]any) string {
	mark, _ := extensions["x-terraform"].(string)
	return mark
}

// modelKind says what a type definition becomes in the model package: "struct" for an object, "alias" for an alias
// of an object (GroupSpec = Group, Listener = OneOfListener), "" for anything else (enums and other primitives stay in
// the SDK).
func modelKind(td codegen.TypeDefinition) string {
	switch {
	case td.IsAlias():
		if !isIdent(td.Schema.GoType) {
			return ""
		}
		// x-go-type-name on an object (GroupSpec = Group) leaves the alias without a schema.
		if td.Schema.OAPISchema == nil {
			return "alias"
		}
		if s, err := resolveNamed(td.TypeName, td.Schema.OAPISchema); err == nil && s.kind == kObject {
			return "alias"
		}
		return ""
	case strings.HasPrefix(td.Schema.GoType, "struct"):
		return "struct"
	default:
		return ""
	}
}

// tfValue is the model field's type: types.String, types.List, jsontypes.Normalized...
func tfValue(p codegen.Property) (string, error) {
	s, err := resolve(p.Schema)
	if err != nil {
		return "", propertyError(p, err)
	}
	return valueTypes[s.kind], nil
}

// tfAttrType is the attribute's attr.Type expression.
func tfAttrType(p codegen.Property) (string, error) {
	s, err := resolve(p.Schema)
	if err == nil {
		var t string
		if t, err = attrType(s); err == nil {
			return t, nil
		}
	}
	return "", propertyError(p, err)
}

// toSDK is the right-hand side of the line that sets the SDK field from the model field.
func toSDK(p codegen.Property) (string, error) {
	field := "m." + p.GoFieldName()
	s, err := resolve(p.Schema)
	if err != nil {
		return "", propertyError(p, err)
	}
	pointer := isPointer(p)
	switch s.kind {
	case kList, kMap:
		if pointer {
			return "", propertyError(p, fmt.Errorf("a pointer to a %s is not supported", valueTypes[s.kind]))
		}
		elem, err := elemTo(*s.elem)
		if err != nil {
			return "", propertyError(p, err)
		}
		return fmt.Sprintf("conv.%sToSDK(ctx, &diags, %s, %s)", collections[s.kind], field, elem), nil
	case kObject:
		if s.name == "" {
			return "", propertyError(p, errAnonymous)
		}
		return fmt.Sprintf("conv.Object%sToSDK(ctx, &diags, %s, %s.ToSDK)", pointerWord(pointer), field, s.name), nil
	case kJSON:
		return fmt.Sprintf("conv.JSON%sToSDK[%s](ctx, &diags, %s)", pointerWord(pointer), s.name, field), nil
	case kEnum:
		return fmt.Sprintf("conv.Enum%sToSDK[%s](%s)", pointerWord(pointer), s.name, field), nil
	case kTime:
		return fmt.Sprintf("conv.Time%sToSDK(&diags, %s)", pointerWord(pointer), field), nil
	default:
		return fmt.Sprintf("conv.%s%sToSDK(%s)", scalars[s.kind], pointerWord(pointer), field), nil
	}
}

// fromSDK is the right-hand side of the line that sets the model field from the SDK field, the model field's current
// value being the prior.
func fromSDK(p codegen.Property) (string, error) {
	field, prior := "v."+p.GoFieldName(), "m."+p.GoFieldName()
	s, err := resolve(p.Schema)
	if err != nil {
		return "", propertyError(p, err)
	}
	pointer := isPointer(p)
	switch s.kind {
	case kList, kMap:
		if pointer {
			return "", propertyError(p, fmt.Errorf("a pointer to a %s is not supported", valueTypes[s.kind]))
		}
		elemType, err := attrType(*s.elem)
		if err != nil {
			return "", propertyError(p, err)
		}
		elem, err := elemFrom(*s.elem)
		if err != nil {
			return "", propertyError(p, err)
		}
		return fmt.Sprintf("conv.%sFromSDK(ctx, &diags, %s, %s, %s, %s)", collections[s.kind], field, prior, elemType, elem), nil
	case kObject:
		if s.name == "" {
			return "", propertyError(p, errAnonymous)
		}
		return fmt.Sprintf("conv.Object%sFromSDK(ctx, &diags, %s, %s, %s{}.AttrTypes(), (*%s).FromSDK)",
			pointerWord(pointer), field, prior, s.name, s.name), nil
	case kJSON:
		return fmt.Sprintf("conv.JSON%sFromSDK(ctx, &diags, %s, %s)", pointerWord(pointer), field, prior), nil
	case kTime:
		return fmt.Sprintf("conv.Time%sFromSDK(%s, %s)", pointerWord(pointer), field, prior), nil
	default:
		name := scalars[s.kind]
		if s.kind == kEnum {
			name = "Enum"
		}
		if pointer {
			return fmt.Sprintf("conv.%sPointerFromSDK(%s)", name, field), nil
		}
		return fmt.Sprintf("conv.%sFromSDK(%s, %s)", name, field, prior), nil
	}
}

type kind int

const (
	kString kind = iota
	kEnum
	kBool
	kInt
	kInt32
	kInt64
	kFloat64
	kTime
	kJSON
	kList
	kMap
	kObject
)

// shape is what a schema is on the Terraform side.
type shape struct {
	kind kind
	// name is the SDK type of an enum or a free-form object (sdk.PlanMode, unstructured.Unstructured), the model type
	// of an object (Group), empty for an anonymous struct.
	name string
	// elem is the element of a list or a map.
	elem *shape
}

var (
	valueTypes = map[kind]string{
		kString: "types.String", kEnum: "types.String", kBool: "types.Bool", kInt: "types.Int64",
		kInt32: "types.Int32", kInt64: "types.Int64", kFloat64: "types.Float64", kTime: "types.String", kJSON: "jsontypes.Normalized",
		kList: "types.List", kMap: "types.Map", kObject: "types.Object",
	}
	scalars = map[kind]string{
		kString: "String", kBool: "Bool", kInt: "Int", kInt32: "Int32", kInt64: "Int64", kFloat64: "Float64",
	}
	scalarValues = map[kind]string{
		kString: "types.StringValue", kBool: "types.BoolValue", kInt: "conv.IntValue", kInt32: "types.Int32Value",
		kInt64: "types.Int64Value", kFloat64: "types.Float64Value",
	}
	goScalars = map[string]kind{
		"string": kString, "bool": kBool, "int": kInt, "int32": kInt32, "int64": kInt64, "float64": kFloat64,
		"time.Time": kTime,
	}
	collections = map[kind]string{kList: "List", kMap: "Map"}

	identifier   = regexp.MustCompile(`^[A-Z][A-Za-z0-9_]*$`)
	errAnonymous = fmt.Errorf("an anonymous struct has no model type: mark the property x-terraform: %s and write its functions by hand", markManual)
)

// resolve reads the SDK Go type of a schema.
func resolve(s codegen.Schema) (shape, error) {
	goType := s.TypeDecl()
	if k, ok := goScalars[goType]; ok {
		return shape{kind: k}, nil
	}
	switch {
	case isIdent(goType):
		return resolveNamed(goType, s.OAPISchema)
	case strings.HasPrefix(goType, "unstructured."), goType == "interface{}", goType == "map[string]interface{}":
		return shape{kind: kJSON, name: goType}, nil
	case strings.HasPrefix(goType, "[]"):
		return container(kList, s.ArrayType)
	case strings.HasPrefix(goType, "map[string]"):
		return container(kMap, s.AdditionalPropertiesType)
	case strings.HasPrefix(goType, "struct"):
		return shape{kind: kObject}, nil
	default:
		return shape{}, fmt.Errorf("Go type %s is not supported", goType)
	}
}

func container(k kind, elem *codegen.Schema) (shape, error) {
	if elem == nil {
		return shape{}, fmt.Errorf("a %s without an element type is not supported", valueTypes[k])
	}
	e, err := resolve(*elem)
	if err != nil {
		return shape{}, err
	}
	return shape{kind: k, elem: &e}, nil
}

// resolveNamed reads a named SDK type from its schema: enums and other primitives keep the SDK type, objects have a
// model type of the same name.
func resolveNamed(name string, schema *openapi3.Schema) (shape, error) {
	if schema == nil {
		return shape{}, fmt.Errorf("type %s has no schema", name)
	}
	if goType, ok := schema.Extensions["x-go-type"].(string); ok {
		if strings.HasPrefix(goType, "unstructured.") {
			return shape{kind: kJSON, name: "sdk." + name}, nil
		}
		// A polymorphic type (OneOfListener): its model is hand-written.
		return shape{kind: kObject, name: name}, nil
	}
	switch {
	case schema.Type.Is(openapi3.TypeString):
		return shape{kind: kEnum, name: "sdk." + name}, nil
	case schema.Type.Is(openapi3.TypeBoolean):
		return shape{kind: kBool}, nil
	case schema.Type.Is(openapi3.TypeInteger):
		switch schema.Format {
		case "int32":
			return shape{kind: kInt32}, nil
		case "int64":
			return shape{kind: kInt64}, nil
		default:
			return shape{kind: kInt}, nil
		}
	case schema.Type.Is(openapi3.TypeNumber):
		return shape{kind: kFloat64}, nil
	case schema.Type.Is(openapi3.TypeArray), len(schema.Properties) == 0 && schema.AdditionalProperties.Schema != nil:
		return shape{}, fmt.Errorf("type %s: a named list or map is not supported", name)
	default:
		return shape{kind: kObject, name: name}, nil
	}
}

func attrType(s shape) (string, error) {
	switch s.kind {
	case kJSON:
		return "jsontypes.NormalizedType{}", nil
	case kList, kMap:
		elem, err := attrType(*s.elem)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("types.%sType{ElemType: %s}", collections[s.kind], elem), nil
	case kObject:
		if s.name == "" {
			return "", errAnonymous
		}
		return fmt.Sprintf("types.ObjectType{AttrTypes: %s{}.AttrTypes()}", s.name), nil
	default:
		return valueTypes[s.kind] + "Type", nil
	}
}

// elemTo is the conv.To converting one element of a list or map.
func elemTo(s shape) (string, error) {
	switch s.kind {
	case kList, kMap:
		elem, err := elemTo(*s.elem)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("conv.%sTo(%s)", collections[s.kind], elem), nil
	case kObject:
		if s.name == "" {
			return "", errAnonymous
		}
		return fmt.Sprintf("conv.ObjectTo(%s.ToSDK)", s.name), nil
	case kJSON:
		return fmt.Sprintf("conv.JSONToSDK[%s]", s.name), nil
	case kEnum:
		return fmt.Sprintf("conv.ScalarTo(conv.EnumToSDK[%s])", s.name), nil
	case kTime:
		return "conv.TimeTo", nil
	default:
		return fmt.Sprintf("conv.ScalarTo(conv.%sToSDK)", scalars[s.kind]), nil
	}
}

// elemFrom is the conv.From converting one element of a list or map.
func elemFrom(s shape) (string, error) {
	switch s.kind {
	case kList, kMap:
		elemType, err := attrType(*s.elem)
		if err != nil {
			return "", err
		}
		elem, err := elemFrom(*s.elem)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("conv.%sFrom(%s, %s)", collections[s.kind], elemType, elem), nil
	case kObject:
		if s.name == "" {
			return "", errAnonymous
		}
		return fmt.Sprintf("conv.ObjectFrom(%s{}.AttrTypes(), (*%s).FromSDK)", s.name, s.name), nil
	case kJSON:
		return fmt.Sprintf("conv.JSONFromSDK[%s]", s.name), nil
	case kEnum:
		return fmt.Sprintf("conv.ScalarFrom(conv.EnumValue[%s])", s.name), nil
	case kTime:
		return "conv.ScalarFrom(conv.TimeValue)", nil
	default:
		return fmt.Sprintf("conv.ScalarFrom(%s)", scalarValues[s.kind]), nil
	}
}

func isIdent(goType string) bool {
	return identifier.MatchString(goType)
}

// isRef tells a $ref property, whose Go type is the referenced type's name, from an inline one.
func isRef(s codegen.Schema) bool {
	return s.RefType == "" && isIdent(s.GoType)
}

func isPointer(p codegen.Property) bool {
	return strings.HasPrefix(p.GoTypeDef(), "*")
}

func pointerWord(pointer bool) string {
	if pointer {
		return "Pointer"
	}
	return ""
}

func propertyError(p codegen.Property, err error) error {
	return fmt.Errorf("property %s: %w", p.JsonFieldName, err)
}
