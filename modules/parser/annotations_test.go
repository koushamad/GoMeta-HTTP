package parser

import (
	"strings"
	"testing"
)

// Test Criterion 1: @model Directive Parsing
func TestParseModelSimple(t *testing.T) {
	comments := []string{"@model: User"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil {
		t.Fatal("expected annotation set, got nil")
	}
	if annSet.Model == nil {
		t.Fatal("expected model annotation, got nil")
	}
	if annSet.Model.Name != "model" {
		t.Errorf("expected name 'model', got '%s'", annSet.Model.Name)
	}
	if annSet.Model.Value != "User" {
		t.Errorf("expected value 'User', got '%s'", annSet.Model.Value)
	}
	if len(annSet.Model.Properties) != 0 {
		t.Errorf("expected no properties, got %d", len(annSet.Model.Properties))
	}
}

func TestParseModelWithSpaces(t *testing.T) {
	// Note: extractComments() already removes "//" prefix and trims
	// So we test with the comment text after processing
	comments := []string{"  @model:  User  "}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || annSet.Model == nil {
		t.Fatal("expected model annotation")
	}
	if annSet.Model.Value != "User" {
		t.Errorf("expected value 'User', got '%s'", annSet.Model.Value)
	}
}

func TestParseModelMixedCase(t *testing.T) {
	comments := []string{"@Model: Product"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || annSet.Model == nil {
		t.Fatal("expected model annotation")
	}
	if annSet.Model.Name != "model" {
		t.Errorf("expected name 'model' (normalized), got '%s'", annSet.Model.Name)
	}
}

func TestParseModelMissingValue(t *testing.T) {
	comments := []string{"@model:"}
	_, err := ParseAnnotations(comments)

	if err == nil {
		t.Fatal("expected error for missing value, got nil")
	}
	if !strings.Contains(err.Error(), "requires a value") {
		t.Errorf("expected error about missing value, got: %v", err)
	}
}

func TestParseModelWithoutColon(t *testing.T) {
	comments := []string{"@model User"}
	_, err := ParseAnnotations(comments)

	if err == nil {
		t.Fatal("expected error for missing colon, got nil")
	}
	if !strings.Contains(err.Error(), "missing ':'") {
		t.Errorf("expected error about missing colon, got: %v", err)
	}
}

// Test Criterion 2: @table Directive Parsing
func TestParseTableSimple(t *testing.T) {
	comments := []string{"@table: users"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || annSet.Table == nil {
		t.Fatal("expected table annotation")
	}
	if annSet.Table.Name != "table" {
		t.Errorf("expected name 'table', got '%s'", annSet.Table.Name)
	}
	if annSet.Table.Value != "users" {
		t.Errorf("expected value 'users', got '%s'", annSet.Table.Value)
	}
}

func TestParseTableWithSchema(t *testing.T) {
	comments := []string{"@table: users schema=public"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || annSet.Table == nil {
		t.Fatal("expected table annotation")
	}
	if annSet.Table.Properties["schema"] != "public" {
		t.Errorf("expected schema 'public', got '%s'", annSet.Table.Properties["schema"])
	}
}

func TestParseTableMultipleProperties(t *testing.T) {
	comments := []string{"@table: users schema=public pk=id"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || annSet.Table == nil {
		t.Fatal("expected table annotation")
	}
	if annSet.Table.Properties["schema"] != "public" {
		t.Errorf("expected schema 'public', got '%s'", annSet.Table.Properties["schema"])
	}
	if annSet.Table.Properties["pk"] != "id" {
		t.Errorf("expected pk 'id', got '%s'", annSet.Table.Properties["pk"])
	}
	if len(annSet.Table.Properties) != 2 {
		t.Errorf("expected 2 properties, got %d", len(annSet.Table.Properties))
	}
}

func TestParseTableMissingValue(t *testing.T) {
	comments := []string{"@table:"}
	_, err := ParseAnnotations(comments)

	if err == nil {
		t.Fatal("expected error for missing value, got nil")
	}
}

func TestParseTablePropertyOrder(t *testing.T) {
	comments := []string{"@table: users pk=id schema=public"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || annSet.Table == nil {
		t.Fatal("expected table annotation")
	}
	if annSet.Table.Properties["schema"] != "public" || annSet.Table.Properties["pk"] != "id" {
		t.Error("properties should be parsed regardless of order")
	}
}

func TestParseTableWithSpacesAroundProperties(t *testing.T) {
	comments := []string{"@table: users   schema=public   pk=id  "}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || annSet.Table == nil {
		t.Fatal("expected table annotation")
	}
	if len(annSet.Table.Properties) != 2 {
		t.Errorf("expected 2 properties, got %d", len(annSet.Table.Properties))
	}
}

// Test Criterion 3: @http Directive Parsing
func TestParseHTTPSimpleGET(t *testing.T) {
	comments := []string{"@http: GET /api/users"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || len(annSet.HTTP) == 0 {
		t.Fatal("expected http annotation")
	}
	if annSet.HTTP[0].Name != "http" {
		t.Errorf("expected name 'http', got '%s'", annSet.HTTP[0].Name)
	}
	if annSet.HTTP[0].Value != "GET /api/users" {
		t.Errorf("expected value 'GET /api/users', got '%s'", annSet.HTTP[0].Value)
	}
}

func TestParseHTTPSimplePOST(t *testing.T) {
	comments := []string{"@http: POST /api/users"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || len(annSet.HTTP) == 0 {
		t.Fatal("expected http annotation")
	}
	if !strings.Contains(annSet.HTTP[0].Value, "POST") {
		t.Errorf("expected POST in value, got '%s'", annSet.HTTP[0].Value)
	}
}

func TestParseHTTPWithPathParams(t *testing.T) {
	comments := []string{"@http: GET /api/users/:id"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || len(annSet.HTTP) == 0 {
		t.Fatal("expected http annotation")
	}
	if !strings.Contains(annSet.HTTP[0].Value, ":id") {
		t.Errorf("expected path parameter :id in value, got '%s'", annSet.HTTP[0].Value)
	}
}

func TestParseHTTPWithProperties(t *testing.T) {
	comments := []string{"@http: method=GET path=/api/users"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || len(annSet.HTTP) == 0 {
		t.Fatal("expected http annotation")
	}
	if annSet.HTTP[0].Properties["method"] != "GET" {
		t.Errorf("expected method 'GET', got '%s'", annSet.HTTP[0].Properties["method"])
	}
	if annSet.HTTP[0].Properties["path"] != "/api/users" {
		t.Errorf("expected path '/api/users', got '%s'", annSet.HTTP[0].Properties["path"])
	}
}

func TestParseHTTPMultipleDirectives(t *testing.T) {
	comments := []string{
		"@http: GET /api/users",
		"@http: POST /api/users",
	}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || len(annSet.HTTP) != 2 {
		t.Fatalf("expected 2 http annotations, got %d", len(annSet.HTTP))
	}
	if !strings.Contains(annSet.HTTP[0].Value, "GET") {
		t.Errorf("expected GET in first annotation, got '%s'", annSet.HTTP[0].Value)
	}
	if !strings.Contains(annSet.HTTP[1].Value, "POST") {
		t.Errorf("expected POST in second annotation, got '%s'", annSet.HTTP[1].Value)
	}
}

func TestParseHTTPMissingRoute(t *testing.T) {
	comments := []string{"@http:"}
	_, err := ParseAnnotations(comments)

	if err == nil {
		t.Fatal("expected error for missing route, got nil")
	}
}

// Test Criterion 4: @policy Directive Parsing
func TestParsePolicySimple(t *testing.T) {
	comments := []string{"@policy: authenticated"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || len(annSet.Policy) == 0 {
		t.Fatal("expected policy annotation")
	}
	if annSet.Policy[0].Name != "policy" {
		t.Errorf("expected name 'policy', got '%s'", annSet.Policy[0].Name)
	}
	if annSet.Policy[0].Value != "authenticated" {
		t.Errorf("expected value 'authenticated', got '%s'", annSet.Policy[0].Value)
	}
}

func TestParsePolicyWithRole(t *testing.T) {
	comments := []string{"@policy: authenticated role=admin"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || len(annSet.Policy) == 0 {
		t.Fatal("expected policy annotation")
	}
	if annSet.Policy[0].Properties["role"] != "admin" {
		t.Errorf("expected role 'admin', got '%s'", annSet.Policy[0].Properties["role"])
	}
}

func TestParsePolicyWithPermission(t *testing.T) {
	comments := []string{"@policy: authenticated permission=write"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || len(annSet.Policy) == 0 {
		t.Fatal("expected policy annotation")
	}
	if annSet.Policy[0].Properties["permission"] != "write" {
		t.Errorf("expected permission 'write', got '%s'", annSet.Policy[0].Properties["permission"])
	}
}

func TestParsePolicyMultipleProperties(t *testing.T) {
	comments := []string{"@policy: authenticated role=admin permission=write"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || len(annSet.Policy) == 0 {
		t.Fatal("expected policy annotation")
	}
	if len(annSet.Policy[0].Properties) != 2 {
		t.Errorf("expected 2 properties, got %d", len(annSet.Policy[0].Properties))
	}
}

func TestParsePolicyMultipleDirectives(t *testing.T) {
	comments := []string{
		"@policy: authenticated",
		"@policy: admin role=admin",
	}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || len(annSet.Policy) != 2 {
		t.Fatalf("expected 2 policy annotations, got %d", len(annSet.Policy))
	}
}

func TestParsePolicyMissingValue(t *testing.T) {
	comments := []string{"@policy:"}
	_, err := ParseAnnotations(comments)

	if err == nil {
		t.Fatal("expected error for missing value, got nil")
	}
}

// Test Criterion 5: Multiple Directives Per Struct
func TestParseAllDirectivesTogether(t *testing.T) {
	comments := []string{
		"@model: User",
		"@table: users schema=public",
		"@http: GET /api/users",
		"@policy: authenticated role=admin",
	}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil {
		t.Fatal("expected annotation set")
	}
	if annSet.Model == nil {
		t.Error("expected model annotation")
	}
	if annSet.Table == nil {
		t.Error("expected table annotation")
	}
	if len(annSet.HTTP) == 0 {
		t.Error("expected http annotation")
	}
	if len(annSet.Policy) == 0 {
		t.Error("expected policy annotation")
	}
	if annSet.Count() != 4 {
		t.Errorf("expected count 4, got %d", annSet.Count())
	}
}

func TestParsePartialDirectives(t *testing.T) {
	comments := []string{
		"@model: User",
		"@http: GET /api/users",
	}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil {
		t.Fatal("expected annotation set")
	}
	if annSet.Model == nil {
		t.Error("expected model annotation")
	}
	if annSet.Table != nil {
		t.Error("expected no table annotation")
	}
	if len(annSet.HTTP) == 0 {
		t.Error("expected http annotation")
	}
	if len(annSet.Policy) != 0 {
		t.Error("expected no policy annotation")
	}
}

func TestParseDirectivesAnyOrder(t *testing.T) {
	comments := []string{
		"@policy: authenticated",
		"@http: GET /api/users",
		"@model: User",
		"@table: users",
	}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil {
		t.Fatal("expected annotation set")
	}
	if annSet.Count() != 4 {
		t.Errorf("expected count 4, got %d", annSet.Count())
	}
}

func TestParseNoDirectives(t *testing.T) {
	comments := []string{
		"This is a regular comment",
		"Another regular comment",
	}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet != nil {
		t.Errorf("expected nil annotation set for no directives, got %v", annSet)
	}
}

// Test Criterion 6: Directive Syntax Validation
func TestValidateUnknownDirective(t *testing.T) {
	comments := []string{"@unknown: value"}
	_, err := ParseAnnotations(comments)

	if err == nil {
		t.Fatal("expected error for unknown directive, got nil")
	}
	if !strings.Contains(err.Error(), "unknown directive") {
		t.Errorf("expected error about unknown directive, got: %v", err)
	}
}

func TestValidateWrongSeparator(t *testing.T) {
	comments := []string{"@model User"}
	_, err := ParseAnnotations(comments)

	if err == nil {
		t.Fatal("expected error for wrong separator, got nil")
	}
}

func TestValidateEmptyDirectiveName(t *testing.T) {
	comments := []string{"@: value"}
	_, err := ParseAnnotations(comments)

	if err == nil {
		t.Fatal("expected error for empty directive name, got nil")
	}
}

func TestValidateDuplicateModel(t *testing.T) {
	comments := []string{
		"@model: User",
		"@model: Product",
	}
	_, err := ParseAnnotations(comments)

	if err == nil {
		t.Fatal("expected error for duplicate @model, got nil")
	}
	if !strings.Contains(err.Error(), "duplicate @model") {
		t.Errorf("expected error about duplicate @model, got: %v", err)
	}
}

func TestValidateDuplicateTable(t *testing.T) {
	comments := []string{
		"@table: users",
		"@table: products",
	}
	_, err := ParseAnnotations(comments)

	if err == nil {
		t.Fatal("expected error for duplicate @table, got nil")
	}
	if !strings.Contains(err.Error(), "duplicate @table") {
		t.Errorf("expected error about duplicate @table, got: %v", err)
	}
}

// Test Criterion 7: Key=Value Property Parsing
func TestParsePropertiesSingle(t *testing.T) {
	props := parseProperties("users schema=public")
	if props["schema"] != "public" {
		t.Errorf("expected schema 'public', got '%s'", props["schema"])
	}
	if len(props) != 1 {
		t.Errorf("expected 1 property, got %d", len(props))
	}
}

func TestParsePropertiesMultiple(t *testing.T) {
	props := parseProperties("users schema=public pk=id version=2")
	if len(props) != 3 {
		t.Errorf("expected 3 properties, got %d", len(props))
	}
	if props["schema"] != "public" {
		t.Errorf("expected schema 'public', got '%s'", props["schema"])
	}
	if props["pk"] != "id" {
		t.Errorf("expected pk 'id', got '%s'", props["pk"])
	}
	if props["version"] != "2" {
		t.Errorf("expected version '2', got '%s'", props["version"])
	}
}

func TestParsePropertiesWithPaths(t *testing.T) {
	props := parseProperties("method=GET path=/api/users")
	if props["method"] != "GET" {
		t.Errorf("expected method 'GET', got '%s'", props["method"])
	}
	if props["path"] != "/api/users" {
		t.Errorf("expected path '/api/users', got '%s'", props["path"])
	}
}

func TestParsePropertiesWithNumbers(t *testing.T) {
	props := parseProperties("timeout=30 version=2")
	if props["timeout"] != "30" {
		t.Errorf("expected timeout '30', got '%s'", props["timeout"])
	}
	if props["version"] != "2" {
		t.Errorf("expected version '2', got '%s'", props["version"])
	}
}

func TestParsePropertiesCaseSensitive(t *testing.T) {
	props := parseProperties("Schema=PUBLIC")
	if props["Schema"] != "PUBLIC" {
		t.Errorf("expected case-sensitive key/value, got '%s'", props["Schema"])
	}
}

func TestParsePropertiesIgnoreNonProperties(t *testing.T) {
	props := parseProperties("GET /api/users method=GET")
	// "GET" and "/api/users" should be ignored (no '=')
	// Only "method=GET" should be parsed
	if len(props) != 1 {
		t.Errorf("expected 1 property, got %d", len(props))
	}
	if props["method"] != "GET" {
		t.Errorf("expected method 'GET', got '%s'", props["method"])
	}
}

// Test Criterion 8: Non-Consecutive Directive Lines
func TestParseNonConsecutiveDirectives(t *testing.T) {
	comments := []string{
		"User represents a system user",
		"@model: User",
		"",
		"@table: users schema=public",
		"This is a database table",
	}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil {
		t.Fatal("expected annotation set")
	}
	if annSet.Model == nil {
		t.Error("expected model annotation")
	}
	if annSet.Table == nil {
		t.Error("expected table annotation")
	}
}

func TestParseMixedCommentTypes(t *testing.T) {
	comments := []string{
		"Regular comment",
		"@model: User",
		"Another comment",
		"@table: users",
		"Yet another comment",
	}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || annSet.Count() != 2 {
		t.Errorf("expected 2 annotations, got %d", annSet.Count())
	}
}

// Test Criterion 9: AnnotationSet Helper Methods
func TestAnnotationSetGet(t *testing.T) {
	comments := []string{
		"@model: User",
		"@table: users",
		"@http: GET /api/users",
		"@policy: authenticated",
	}
	annSet, _ := ParseAnnotations(comments)

	modelAnns := annSet.Get("model")
	if len(modelAnns) != 1 {
		t.Errorf("expected 1 model annotation, got %d", len(modelAnns))
	}

	tableAnns := annSet.Get("table")
	if len(tableAnns) != 1 {
		t.Errorf("expected 1 table annotation, got %d", len(tableAnns))
	}

	httpAnns := annSet.Get("http")
	if len(httpAnns) != 1 {
		t.Errorf("expected 1 http annotation, got %d", len(httpAnns))
	}

	policyAnns := annSet.Get("policy")
	if len(policyAnns) != 1 {
		t.Errorf("expected 1 policy annotation, got %d", len(policyAnns))
	}

	unknownAnns := annSet.Get("unknown")
	if unknownAnns != nil {
		t.Errorf("expected nil for unknown type, got %v", unknownAnns)
	}
}

func TestAnnotationSetHas(t *testing.T) {
	comments := []string{
		"@model: User",
		"@http: GET /api/users",
	}
	annSet, _ := ParseAnnotations(comments)

	if !annSet.Has("model") {
		t.Error("expected Has('model') to be true")
	}
	if !annSet.Has("http") {
		t.Error("expected Has('http') to be true")
	}
	if annSet.Has("table") {
		t.Error("expected Has('table') to be false")
	}
	if annSet.Has("policy") {
		t.Error("expected Has('policy') to be false")
	}
}

func TestAnnotationSetCount(t *testing.T) {
	comments := []string{
		"@model: User",
		"@table: users",
		"@http: GET /api/users",
		"@http: POST /api/users",
		"@policy: authenticated",
	}
	annSet, _ := ParseAnnotations(comments)

	if annSet.Count() != 5 {
		t.Errorf("expected count 5, got %d", annSet.Count())
	}
}

func TestAnnotationSetNilSafe(t *testing.T) {
	var annSet *AnnotationSet

	if annSet.Count() != 0 {
		t.Error("expected nil AnnotationSet.Count() to be 0")
	}
	if annSet.Has("model") {
		t.Error("expected nil AnnotationSet.Has() to be false")
	}
	if annSet.Get("model") != nil {
		t.Error("expected nil AnnotationSet.Get() to be nil")
	}
}

// Test Criterion 10: Edge Cases
func TestEdgeCaseAlphanumericValues(t *testing.T) {
	comments := []string{"@model: User123_v2"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet.Model.Value != "User123_v2" {
		t.Errorf("expected value 'User123_v2', got '%s'", annSet.Model.Value)
	}
}

func TestEdgeCasePathParameters(t *testing.T) {
	comments := []string{"@http: GET /api/v1/users/:id/:action"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if !strings.Contains(annSet.HTTP[0].Value, ":id") || !strings.Contains(annSet.HTTP[0].Value, ":action") {
		t.Errorf("expected path parameters in value, got '%s'", annSet.HTTP[0].Value)
	}
}

func TestEdgeCaseDotNotation(t *testing.T) {
	comments := []string{"@policy: role.admin.super"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if !strings.Contains(annSet.Policy[0].Value, "role.admin.super") {
		t.Errorf("expected dot notation in value, got '%s'", annSet.Policy[0].Value)
	}
}

func TestEdgeCaseVeryLongValue(t *testing.T) {
	longValue := strings.Repeat("a", 1000)
	comments := []string{"@model: " + longValue}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error for long value, got: %v", err)
	}
	if annSet.Model.Value != longValue {
		t.Error("expected long value to be preserved")
	}
}

func TestEdgeCaseEmptyCommentList(t *testing.T) {
	annSet, err := ParseAnnotations([]string{})

	if err != nil {
		t.Fatalf("expected no error for empty comments, got: %v", err)
	}
	if annSet != nil {
		t.Errorf("expected nil for empty comments, got %v", annSet)
	}
}

func TestEdgeCaseNilCommentList(t *testing.T) {
	annSet, err := ParseAnnotations(nil)

	if err != nil {
		t.Fatalf("expected no error for nil comments, got: %v", err)
	}
	if annSet != nil {
		t.Errorf("expected nil for nil comments, got %v", annSet)
	}
}

// Test validation helper functions
func TestIsValidDirectiveName(t *testing.T) {
	validNames := []string{"model", "table", "http", "policy", "MODEL", "Table", "HTTP", "Policy"}
	for _, name := range validNames {
		if !isValidDirectiveName(name) {
			t.Errorf("expected '%s' to be valid directive name", name)
		}
	}

	invalidNames := []string{"unknown", "test", "foo", ""}
	for _, name := range invalidNames {
		if isValidDirectiveName(name) {
			t.Errorf("expected '%s' to be invalid directive name", name)
		}
	}
}

func TestIsValidPropertyKey(t *testing.T) {
	validKeys := []string{"schema", "pk", "role", "version", "user_id", "Schema123"}
	for _, key := range validKeys {
		if !isValidPropertyKey(key) {
			t.Errorf("expected '%s' to be valid property key", key)
		}
	}

	invalidKeys := []string{"", "sch-ema", "sch ema", "sch@ema", "sch.ema"}
	for _, key := range invalidKeys {
		if isValidPropertyKey(key) {
			t.Errorf("expected '%s' to be invalid property key", key)
		}
	}
}

func TestValidateAnnotationNil(t *testing.T) {
	err := ValidateAnnotation(nil)
	if err == nil {
		t.Fatal("expected error for nil annotation")
	}
}

func TestValidateAnnotationEmptyValue(t *testing.T) {
	ann := &Annotation{
		Name:       "model",
		Value:      "   ",
		Properties: map[string]string{},
		LineNumber: 0,
	}
	err := ValidateAnnotation(ann)
	if err == nil {
		t.Fatal("expected error for empty value")
	}
}

// Test preserving original line
func TestAnnotationRawFieldPreserved(t *testing.T) {
	// Note: extractComments() already removes "//" and trims
	// So the "original" here is what we get after extractComments()
	original := "@model: User"
	comments := []string{original}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet == nil || annSet.Model == nil {
		t.Fatal("expected model annotation")
	}
	if annSet.Model.Raw != original {
		t.Errorf("expected raw to preserve original line, got '%s'", annSet.Model.Raw)
	}
}

// Test line number tracking
func TestAnnotationLineNumber(t *testing.T) {
	comments := []string{
		"Regular comment",
		"@model: User",
		"Another comment",
		"@table: users",
	}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet.Model.LineNumber != 1 {
		t.Errorf("expected model at line 1, got %d", annSet.Model.LineNumber)
	}
	if annSet.Table.LineNumber != 3 {
		t.Errorf("expected table at line 3, got %d", annSet.Table.LineNumber)
	}
}

// Test equals separator as alternative to colon
func TestParseWithEqualsSeparator(t *testing.T) {
	comments := []string{"@model= User"}
	annSet, err := ParseAnnotations(comments)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if annSet.Model.Value != "User" {
		t.Errorf("expected value 'User', got '%s'", annSet.Model.Value)
	}
}

// Integration test: Parse annotations from real Go file
func TestAnnotationIntegrationWithASTParser(t *testing.T) {
	p := NewASTParser()
	structs, err := p.ExtractStructsFromPackage("testdata/annotated")

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if len(structs) != 3 {
		t.Fatalf("expected 3 structs, got %d", len(structs))
	}

	// Find User struct
	var userStruct *StructDefinition
	for _, s := range structs {
		if s.Name == "User" {
			userStruct = s
			break
		}
	}

	if userStruct == nil {
		t.Fatal("User struct not found")
	}

	// Verify annotations are populated
	if userStruct.Annotations == nil {
		t.Fatal("expected User struct to have annotations")
	}

	// Verify @model
	if userStruct.Annotations.Model == nil {
		t.Fatal("expected @model annotation")
	}
	if userStruct.Annotations.Model.Value != "User" {
		t.Errorf("expected model value 'User', got '%s'", userStruct.Annotations.Model.Value)
	}

	// Verify @table
	if userStruct.Annotations.Table == nil {
		t.Fatal("expected @table annotation")
	}
	if userStruct.Annotations.Table.Properties["schema"] != "public" {
		t.Errorf("expected schema 'public', got '%s'", userStruct.Annotations.Table.Properties["schema"])
	}

	// Verify @http
	if len(userStruct.Annotations.HTTP) != 2 {
		t.Fatalf("expected 2 @http annotations, got %d", len(userStruct.Annotations.HTTP))
	}

	// Verify @policy
	if len(userStruct.Annotations.Policy) != 1 {
		t.Fatalf("expected 1 @policy annotation, got %d", len(userStruct.Annotations.Policy))
	}

	// Find Config struct (should have no annotations)
	var configStruct *StructDefinition
	for _, s := range structs {
		if s.Name == "Config" {
			configStruct = s
			break
		}
	}

	if configStruct == nil {
		t.Fatal("Config struct not found")
	}

	if configStruct.Annotations != nil {
		t.Errorf("expected Config struct to have nil annotations, got %v", configStruct.Annotations)
	}
}
