#!/bin/bash
# generate-godoc.sh - Generate API documentation from godoc comments
# Version: 1.0
# Last Updated: November 10, 2025

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
DOCS_DIR="$PROJECT_ROOT/docs/api"

echo -e "${GREEN}GoMeta API Documentation Generator${NC}"
echo "==========================================="
echo ""

# Check if godoc is installed
if ! command -v godoc &> /dev/null; then
    echo -e "${YELLOW}godoc not installed. Installing...${NC}"
    go install golang.org/x/tools/cmd/godoc@latest
fi

# Check if pkgsite is installed (modern alternative to godoc)
if ! command -v pkgsite &> /dev/null; then
    echo -e "${YELLOW}pkgsite not installed. Installing...${NC}"
    go install golang.org/x/pkgsite/cmd/pkgsite@latest
fi

echo -e "${GREEN}Step 1: Starting godoc server${NC}"
echo "Starting godoc server on http://localhost:6060"
echo "Press Ctrl+C when done viewing documentation"
echo ""

# Start godoc server (will block until interrupted)
godoc -http=:6060 &
GODOC_PID=$!

echo -e "${GREEN}godoc server started (PID: $GODOC_PID)${NC}"
echo ""
echo -e "${YELLOW}View API documentation at:${NC}"
echo "  - http://localhost:6060/pkg/github.com/kousha/gometa/"
echo "  - http://localhost:6060/pkg/github.com/kousha/gometa/core/"
echo "  - http://localhost:6060/pkg/github.com/kousha/gometa/errors/"
echo "  - http://localhost:6060/pkg/github.com/kousha/gometa/internal/context/"
echo "  - http://localhost:6060/pkg/github.com/kousha/gometa/internal/events/"
echo ""
echo -e "${GREEN}Press Enter to stop the godoc server${NC}"
read

# Stop godoc server
kill $GODOC_PID
echo -e "${GREEN}godoc server stopped${NC}"
echo ""

# Generate package documentation as text files
echo -e "${GREEN}Step 2: Generating package documentation${NC}"

packages=(
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/errors"
    "github.com/kousha/gometa/internal/context"
    "github.com/kousha/gometa/internal/events"
    "github.com/kousha/gometa/internal/dag"
    "github.com/kousha/gometa/modules/parser"
    "github.com/kousha/gometa/modules/generator"
)

for pkg in "${packages[@]}"; do
    pkg_name=$(basename "$pkg")
    echo "Generating documentation for $pkg..."

    # Extract package name from path
    go doc "$pkg" > "$DOCS_DIR/${pkg_name}-godoc.txt" 2>&1 || true

    echo -e "${GREEN}✓${NC} Created ${pkg_name}-godoc.txt"
done

echo ""
echo -e "${GREEN}Step 3: Documentation generation complete${NC}"
echo "Generated files in: $DOCS_DIR"
echo ""

# Generate index of all exported symbols
echo -e "${GREEN}Step 4: Generating symbol index${NC}"
cd "$PROJECT_ROOT"

{
    echo "# GoMeta API Symbol Index"
    echo ""
    echo "**Generated**: $(date)"
    echo ""
    echo "## Exported Packages"
    echo ""

    for pkg in "${packages[@]}"; do
        pkg_name=$(basename "$pkg")
        echo "### $pkg_name"
        echo ""
        echo "\`\`\`"
        go doc -short "$pkg" 2>&1 || echo "No documentation available"
        echo "\`\`\`"
        echo ""
    done
} > "$DOCS_DIR/symbol-index.md"

echo -e "${GREEN}✓${NC} Created symbol-index.md"
echo ""

# Generate README index
echo -e "${GREEN}Step 5: Updating API documentation index${NC}"

{
    echo "# API Documentation Index"
    echo ""
    echo "**Last Updated**: $(date)"
    echo ""
    echo "## Documentation Files"
    echo ""
    echo "### Hand-Written API Docs"
    echo ""

    for file in "$DOCS_DIR"/*.md; do
        if [[ $(basename "$file") != "README.md" ]] && [[ $(basename "$file") != "symbol-index.md" ]]; then
            filename=$(basename "$file")
            title=$(grep -m 1 "^# " "$file" | sed 's/^# //' || echo "$filename")
            size=$(wc -l < "$file" | tr -d ' ')
            echo "- [$title]($filename) ($size lines)"
        fi
    done

    echo ""
    echo "### Generated godoc Files"
    echo ""

    for file in "$DOCS_DIR"/*-godoc.txt; do
        if [[ -f "$file" ]]; then
            filename=$(basename "$file")
            pkg_name=$(echo "$filename" | sed 's/-godoc.txt//')
            echo "- [$pkg_name godoc]($filename)"
        fi
    done

    echo ""
    echo "### Indexes"
    echo ""
    echo "- [Symbol Index](symbol-index.md) - All exported symbols"
    echo ""
    echo "## Online Documentation"
    echo ""
    echo "- [pkg.go.dev](https://pkg.go.dev/github.com/kousha/gometa)"
    echo "- Local godoc: \`godoc -http=:6060\` then visit http://localhost:6060"
    echo ""
    echo "## Generating Documentation"
    echo ""
    echo "\`\`\`bash"
    echo "# Generate godoc"
    echo "./scripts/generate-godoc.sh"
    echo ""
    echo "# View locally"
    echo "godoc -http=:6060"
    echo "\`\`\`"
} > "$DOCS_DIR/README.md"

echo -e "${GREEN}✓${NC} Updated README.md"
echo ""

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}API Documentation Generation Complete!${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo "Files generated:"
echo "  - $DOCS_DIR/README.md (index)"
echo "  - $DOCS_DIR/symbol-index.md (symbol index)"
echo "  - $DOCS_DIR/*-godoc.txt (package docs)"
echo ""
echo "View online at: https://pkg.go.dev/github.com/kousha/gometa"
echo "View locally: godoc -http=:6060"
