---
title: "Plugin System Test Data"
type: "Reference"
description: "Test fixtures including valid, invalid, and multi-plugin scenarios for comprehensive plugin system testing"
status: "published"
created: "2025-10-30"
updated: "2025-10-30"
tags:
  - "test-data"
  - "fixtures"
  - "plugin-system"
  - "testing"
audience:
  - "developers"
  - "testers"
---

# Plugin Test Data

This directory contains test fixtures for plugin system testing.

## Files

- `valid-plugin.plugin.json` - Valid plugin metadata for testing
- `invalid-plugin.plugin.json` - Invalid metadata (missing required fields)
- `another-plugin.plugin.json` - Second valid plugin for multi-plugin tests
- `not-a-plugin.txt` - Non-plugin file (should be skipped)
- Mock executables are created dynamically in tests

## Usage

These files are used by:
- `discovery_test.go` - Plugin discovery tests
- `manager_test.go` - Plugin manager integration tests

Do not modify these files unless updating test cases.
