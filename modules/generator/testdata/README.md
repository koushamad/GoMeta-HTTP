---
title: "Generator Module Test Data"
type: "Reference"
description: "Test fixtures including model and handler templates for generator module testing"
status: "published"
created: "2025-10-28"
updated: "2025-10-28"
tags:
  - "test-data"
  - "fixtures"
  - "templates"
  - "generator"
audience:
  - "developers"
  - "testers"
---

# Generator Module Test Data

This directory contains test fixtures for the generator module.

## Templates

- `model.tmpl` - Sample template for generating model structs
- `handler.tmpl` - Sample template for generating HTTP handlers

## Usage

These templates are used by `generator_test.go` to verify template rendering
and code generation functionality.

## Template Variables

Templates have access to:
- `.Struct` - The EnrichedStruct being generated
- `.Metadata` - StructMetadata including relationships
- `.Config` - Project configuration
- `.Target` - Current GenerationTarget
- `.Data` - Custom data map

## Example

```go
engine := template.NewEngine()
engine.LoadTemplate("model.tmpl", testdata["model.tmpl"])

genCtx := NewGenerationContext(enrichedStruct, metadata, TargetModel)
content, err := engine.Execute("model.tmpl", genCtx)
```
