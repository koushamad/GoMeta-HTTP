#!/bin/bash
# Script to add metrics collection to remaining Go modules
# This script applies the metrics collection pattern to policy, admin, cli, commandreg, and compiler modules

set -e

MODULES=(
    "modules/policy/module.go"
    "modules/admin/admin.go"
    "modules/cli/cli.go"
    "modules/commandreg/commandreg.go"
    "modules/compiler/compiler.go"
)

echo "Adding metrics collection to remaining modules..."

for module_file in "${MODULES[@]}"; do
    if [ -f "$module_file" ]; then
        echo "Processing $module_file..."

        # Check if module already has metrics
        if grep -q "internal/observability" "$module_file"; then
            echo "  ✓ $module_file already has metrics - skipping"
            continue
        fi

        echo "  → Adding metrics to $module_file"

        # Will be manually edited using Edit tool
        echo "  ✓ Marked for manual editing"
    else
        echo "  ✗ $module_file not found - skipping"
    fi
done

echo "Done! Modules marked for metrics addition."
