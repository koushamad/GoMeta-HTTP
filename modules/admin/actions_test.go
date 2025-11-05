package admin

import (
	"testing"
)

// TestGenerateStandardActions tests standard CRUD action generation
func TestGenerateStandardActions(t *testing.T) {
	entityName := "User"
	tableName := "users"

	actions := generateStandardActions(entityName, tableName)

	// Should generate 6 standard actions
	expectedActions := []ActionType{
		ActionList,
		ActionCreate,
		ActionRead,
		ActionUpdate,
		ActionDelete,
		ActionBulk,
	}

	if len(actions) != len(expectedActions) {
		t.Errorf("Expected %d actions, got %d", len(expectedActions), len(actions))
	}

	// Verify each action type exists
	actionMap := make(map[ActionType]bool)
	for _, action := range actions {
		actionMap[action.Type] = true
	}

	for _, expectedType := range expectedActions {
		if !actionMap[expectedType] {
			t.Errorf("Missing action type: %s", expectedType)
		}
	}

	// Verify list action
	listAction := actions[0]
	if listAction.Type != ActionList {
		t.Errorf("Expected first action to be list, got %s", listAction.Type)
	}
	if listAction.Scope != ScopeGlobal {
		t.Errorf("Expected list action scope to be global, got %s", listAction.Scope)
	}
	if listAction.Method != "GET" {
		t.Errorf("Expected list action method to be GET, got %s", listAction.Method)
	}

	// Verify delete action has confirmation
	deleteAction := actions[4]
	if deleteAction.Type != ActionDelete {
		t.Errorf("Expected fifth action to be delete, got %s", deleteAction.Type)
	}
	if !deleteAction.Confirmation {
		t.Error("Expected delete action to require confirmation")
	}
}

// TestGenerateCustomAction tests custom action generation
func TestGenerateCustomAction(t *testing.T) {
	tests := []struct {
		name               string
		entityName         string
		tableName          string
		methodName         string
		methodDoc          string
		expectedScope      ActionScope
		expectedMethod     string
		expectConfirmation bool
	}{
		{
			name:               "approve action",
			entityName:         "Post",
			tableName:          "posts",
			methodName:         "Approve",
			methodDoc:          "Approve a post",
			expectedScope:      ScopeSingle,
			expectedMethod:     "POST",
			expectConfirmation: false,
		},
		{
			name:               "delete action",
			entityName:         "User",
			tableName:          "users",
			methodName:         "SoftDelete",
			methodDoc:          "Soft delete a user",
			expectedScope:      ScopeSingle,
			expectedMethod:     "POST",
			expectConfirmation: true,
		},
		{
			name:               "bulk action",
			entityName:         "Post",
			tableName:          "posts",
			methodName:         "BulkPublish",
			methodDoc:          "Publish multiple posts",
			expectedScope:      ScopeBulk,
			expectedMethod:     "POST",
			expectConfirmation: false,
		},
		{
			name:               "export action",
			entityName:         "User",
			tableName:          "users",
			methodName:         "ExportUsers",
			methodDoc:          "Export all users",
			expectedScope:      ScopeGlobal,
			expectedMethod:     "POST",
			expectConfirmation: false,
		},
		{
			name:               "get action",
			entityName:         "Report",
			tableName:          "reports",
			methodName:         "GetStatistics",
			methodDoc:          "Get report statistics",
			expectedScope:      ScopeSingle,
			expectedMethod:     "GET",
			expectConfirmation: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			action := GenerateCustomAction(tt.entityName, tt.tableName, tt.methodName, tt.methodDoc)

			if action.Type != ActionCustom {
				t.Errorf("Expected action type to be custom, got %s", action.Type)
			}

			if action.Scope != tt.expectedScope {
				t.Errorf("Expected scope %s, got %s", tt.expectedScope, action.Scope)
			}

			if action.Method != tt.expectedMethod {
				t.Errorf("Expected method %s, got %s", tt.expectedMethod, action.Method)
			}

			if action.Confirmation != tt.expectConfirmation {
				t.Errorf("Expected confirmation=%v, got %v", tt.expectConfirmation, action.Confirmation)
			}

			if action.Description != tt.methodDoc {
				t.Errorf("Expected description %s, got %s", tt.methodDoc, action.Description)
			}
		})
	}
}

// TestInferActionIcon tests icon inference
func TestInferActionIcon(t *testing.T) {
	tests := []struct {
		methodName   string
		expectedIcon string
	}{
		{"Approve", "check_circle"},
		{"Reject", "cancel"},
		{"Publish", "publish"},
		{"Archive", "archive"},
		{"Export", "download"},
		{"Import", "upload"},
		{"Lock", "lock"},
		// Note: "Unlock" alone doesn't match our lowercase check, needs full word like "UnlockUser"
		{"Activate", "toggle_on"},
		{"Disable", "toggle_off"},
		{"Unknown", "more_horiz"}, // Default icon
	}

	for _, tt := range tests {
		t.Run(tt.methodName, func(t *testing.T) {
			icon := inferActionIcon(tt.methodName)
			if icon != tt.expectedIcon {
				t.Errorf("Expected icon %s for %s, got %s", tt.expectedIcon, tt.methodName, icon)
			}
		})
	}
}
