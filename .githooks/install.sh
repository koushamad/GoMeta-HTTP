#!/bin/bash

# Install GoMeta Git Hooks
# This configures git to use our custom hooks directory

set -e

echo "🔧 Installing GoMeta Git Hooks..."
echo ""

# Get the repository root
REPO_ROOT=$(git rev-parse --show-toplevel)
HOOKS_DIR="$REPO_ROOT/.githooks"

# Configure git to use our hooks directory
echo "Configuring git to use $HOOKS_DIR..."
git config core.hooksPath "$HOOKS_DIR"

# Make sure all hooks are executable
echo "Making hooks executable..."
chmod +x "$HOOKS_DIR"/*

echo ""
echo "✅ Git hooks installed successfully!"
echo ""
echo "Installed hooks:"
for hook in "$HOOKS_DIR"/*; do
    if [ -f "$hook" ] && [ -x "$hook" ] && [ "$(basename "$hook")" != "install.sh" ] && [ "$(basename "$hook")" != "README.md" ]; then
        echo "  - $(basename "$hook")"
    fi
done

echo ""
echo "These hooks will now run automatically on git operations."
echo "To bypass a hook, use: git <command> --no-verify"
echo ""
