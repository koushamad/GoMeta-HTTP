package admin

import (
	"strings"
)

// generateStandardActions generates standard CRUD actions for an entity
func generateStandardActions(entityName string, tableName string) []ActionMetadata {
	actions := make([]ActionMetadata, 0, 6)

	// List action
	actions = append(actions, ActionMetadata{
		Name:        "list",
		Type:        ActionList,
		Label:       "List " + pluralize(entityName),
		Icon:        "list",
		Description: "List all " + strings.ToLower(pluralize(entityName)),
		Scope:       ScopeGlobal,
		Endpoint:    "/api/" + tableName,
		Method:      "GET",
	})

	// Create action
	actions = append(actions, ActionMetadata{
		Name:        "create",
		Type:        ActionCreate,
		Label:       "Create " + entityName,
		Icon:        "add",
		Description: "Create a new " + strings.ToLower(entityName),
		Scope:       ScopeGlobal,
		Endpoint:    "/api/" + tableName,
		Method:      "POST",
	})

	// Read action
	actions = append(actions, ActionMetadata{
		Name:        "read",
		Type:        ActionRead,
		Label:       "View " + entityName,
		Icon:        "visibility",
		Description: "View " + strings.ToLower(entityName) + " details",
		Scope:       ScopeSingle,
		Endpoint:    "/api/" + tableName + "/:id",
		Method:      "GET",
	})

	// Update action
	actions = append(actions, ActionMetadata{
		Name:        "update",
		Type:        ActionUpdate,
		Label:       "Update " + entityName,
		Icon:        "edit",
		Description: "Update " + strings.ToLower(entityName) + " information",
		Scope:       ScopeSingle,
		Endpoint:    "/api/" + tableName + "/:id",
		Method:      "PUT",
	})

	// Delete action
	actions = append(actions, ActionMetadata{
		Name:         "delete",
		Type:         ActionDelete,
		Label:        "Delete " + entityName,
		Icon:         "delete",
		Description:  "Delete " + strings.ToLower(entityName),
		Scope:        ScopeSingle,
		Confirmation: true,
		Endpoint:     "/api/" + tableName + "/:id",
		Method:       "DELETE",
	})

	// Bulk delete action
	actions = append(actions, ActionMetadata{
		Name:         "bulk_delete",
		Type:         ActionBulk,
		Label:        "Delete Selected",
		Icon:         "delete_sweep",
		Description:  "Delete multiple " + strings.ToLower(pluralize(entityName)),
		Scope:        ScopeBulk,
		Confirmation: true,
		Endpoint:     "/api/" + tableName + "/bulk-delete",
		Method:       "POST",
	})

	return actions
}

// GenerateCustomAction generates a custom action from method metadata
func GenerateCustomAction(entityName string, tableName string, methodName string, methodDoc string) ActionMetadata {
	// Convert method name to action name (CamelCase to snake_case)
	actionName := toSnakeCase(methodName)

	// Generate label from method name
	label := formatLabel(methodName)

	// Determine if confirmation is needed (based on method name)
	needsConfirmation := strings.Contains(strings.ToLower(methodName), "delete") ||
		strings.Contains(strings.ToLower(methodName), "remove") ||
		strings.Contains(strings.ToLower(methodName), "archive") ||
		strings.Contains(strings.ToLower(methodName), "cancel")

	// Determine scope (single, bulk, or global)
	scope := ScopeSingle
	if strings.Contains(strings.ToLower(methodName), "bulk") ||
		strings.Contains(strings.ToLower(methodName), "batch") ||
		strings.Contains(strings.ToLower(methodName), "all") {
		scope = ScopeBulk
	} else if strings.Contains(strings.ToLower(methodName), "export") ||
		strings.Contains(strings.ToLower(methodName), "import") {
		scope = ScopeGlobal
	}

	// Determine HTTP method
	method := "POST"
	if strings.HasPrefix(strings.ToLower(methodName), "get") ||
		strings.HasPrefix(strings.ToLower(methodName), "list") ||
		strings.HasPrefix(strings.ToLower(methodName), "fetch") {
		method = "GET"
	}

	// Generate endpoint
	endpoint := "/api/" + tableName + "/" + actionName
	if scope == ScopeSingle {
		endpoint = "/api/" + tableName + "/:id/" + actionName
	}

	return ActionMetadata{
		Name:         actionName,
		Type:         ActionCustom,
		Label:        label,
		Icon:         inferActionIcon(methodName),
		Description:  methodDoc,
		Scope:        scope,
		Confirmation: needsConfirmation,
		Endpoint:     endpoint,
		Method:       method,
	}
}

// inferActionIcon infers an icon based on the action name
func inferActionIcon(methodName string) string {
	methodLower := strings.ToLower(methodName)

	iconMap := map[string]string{
		"approve":  "check_circle",
		"reject":   "cancel",
		"publish":  "publish",
		"archive":  "archive",
		"restore":  "restore",
		"export":   "download",
		"import":   "upload",
		"send":     "send",
		"share":    "share",
		"copy":     "content_copy",
		"clone":    "content_copy",
		"lock":     "lock",
		"unlock":   "lock_open",
		"activate": "toggle_on",
		"disable":  "toggle_off",
		"refresh":  "refresh",
		"sync":     "sync",
		"search":   "search",
		"filter":   "filter_list",
	}

	for keyword, icon := range iconMap {
		if strings.Contains(methodLower, keyword) {
			return icon
		}
	}

	// Default icon
	return "more_horiz"
}
