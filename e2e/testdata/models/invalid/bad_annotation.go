package models

// BadAnnotation has malformed gometa annotations
// @gometa:api endpoints=invalid_value_not_crud
// @gometa:invalid_module unknown=syntax
type BadAnnotation struct {
	// @gometa:api required=not_a_boolean
	Field string `json:"field"`
}
