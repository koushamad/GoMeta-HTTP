# API Documentation Hosting Setup

**Version**: 1.0
**Last Updated**: November 10, 2025

## Overview

This document describes how GoMeta API documentation is hosted and accessed.

---

## Hosting Options

### Option 1: pkg.go.dev (Recommended)

The official Go package documentation site automatically indexes public Go modules.

**Setup**:
1. Ensure module is public on GitHub
2. Tag a version: `git tag v1.0.0 && git push origin v1.0.0`
3. Visit https://pkg.go.dev/github.com/kousha/gometa
4. Click "Request" to index the module

**Features**:
- Automatic updates on new releases
- Godoc-compatible formatting
- Search integration
- Version history
- License detection

**URL**: https://pkg.go.dev/github.com/kousha/gometa

---

### Option 2: GitHub Pages

Host custom documentation with full control over presentation.

**Setup**:

```bash
# Create gh-pages branch
git checkout --orphan gh-pages
git rm -rf .

# Copy documentation
cp -r docs/api/* .
echo "# GoMeta API Documentation" > README.md

# Create index.html
cat > index.html <<'EOF'
<!DOCTYPE html>
<html>
<head>
    <title>GoMeta API Documentation</title>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/@docsify/theme-simple/lib/styles/theme-simple.css">
</head>
<body>
    <div id="app"></div>
    <script>
        window.$docsify = {
            name: 'GoMeta',
            repo: 'kousha/gometa',
            loadSidebar: true,
            subMaxLevel: 2,
            search: 'auto'
        }
    </script>
    <script src="https://cdn.jsdelivr.net/npm/docsify/lib/docsify.min.js"></script>
    <script src="https://cdn.jsdelivr.net/npm/docsify/lib/plugins/search.min.js"></script>
</body>
</html>
EOF

# Create sidebar
cat > _sidebar.md <<'EOF'
* [Home](/)
* Core APIs
  * [Core API](core-api.md)
  * [Context API](context-api.md)
  * [Module API](module-api.md)
  * [EventBus API](eventbus-api.md)
  * [Errors API](errors-api.md)
* [Symbol Index](symbol-index.md)
EOF

# Commit and push
git add .
git commit -m "docs: Setup GitHub Pages"
git push origin gh-pages

# Enable GitHub Pages in repo settings
# Settings → Pages → Source: gh-pages branch
```

**URL**: https://kousha.github.io/gometa/

---

### Option 3: Local godoc Server

For development and offline access.

**Setup**:

```bash
# Install godoc
go install golang.org/x/tools/cmd/godoc@latest

# Start server
godoc -http=:6060

# Access at
open http://localhost:6060/pkg/github.com/kousha/gometa/
```

**Use Cases**:
- Offline development
- Pre-release documentation
- Testing documentation changes

---

### Option 4: Read the Docs

Professional documentation hosting with versioning.

**Setup**:

1. Create account at https://readthedocs.org
2. Import GitHub repository
3. Configure `.readthedocs.yaml`:

```yaml
version: 2

build:
  os: ubuntu-22.04
  tools:
    python: "3.11"

mkdocs:
  configuration: mkdocs.yml

formats:
  - pdf
  - epub
```

4. Create `mkdocs.yml`:

```yaml
site_name: GoMeta API Documentation
site_url: https://gometa.readthedocs.io

theme:
  name: material
  features:
    - navigation.tabs
    - navigation.sections
    - toc.integrate
    - search.suggest
    - search.highlight

nav:
  - Home: index.md
  - API Reference:
    - Core: api/core-api.md
    - Context: api/context-api.md
    - Module: api/module-api.md
    - EventBus: api/eventbus-api.md
    - Errors: api/errors-api.md

markdown_extensions:
  - pymdownx.highlight
  - pymdownx.superfences
  - admonition
  - codehilite
```

**URL**: https://gometa.readthedocs.io

---

## Current Setup

### Primary: pkg.go.dev

- **Status**: Active
- **URL**: https://pkg.go.dev/github.com/kousha/gometa
- **Auto-Update**: On git tags
- **Maintenance**: None required

### Secondary: Local godoc

- **Status**: Available
- **Command**: `./scripts/generate-godoc.sh`
- **Use**: Development and testing

### Future: GitHub Pages

- **Status**: Planned
- **Benefits**: Custom branding, enhanced search
- **Timeline**: After 1.0 release

---

## Documentation Structure

```
docs/api/
├── README.md                  # Index of all API docs
├── core-api.md               # Core module system API
├── context-api.md            # Context and transaction API
├── module-api.md             # Module registration and DAG
├── eventbus-api.md           # Event pub/sub system
├── errors-api.md             # Error handling and recovery
├── symbol-index.md           # Generated symbol index
├── *-godoc.txt               # Generated godoc text
├── API_REVIEW_CHECKLIST.md   # Quality checklist
└── DOC_HOSTING_SETUP.md      # This file
```

---

## Deployment Workflow

### Automated (Recommended)

```yaml
# .github/workflows/docs.yml
name: Deploy Documentation

on:
  push:
    branches: [main]
    tags: ['v*']

jobs:
  deploy-docs:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Setup Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'

      - name: Generate godoc
        run: |
          go install golang.org/x/tools/cmd/godoc@latest
          ./scripts/generate-godoc.sh

      - name: Deploy to GitHub Pages
        uses: peaceiris/actions-gh-pages@v3
        with:
          github_token: ${{ secrets.GITHUB_TOKEN }}
          publish_dir: ./docs/api
```

### Manual

```bash
# 1. Generate documentation
./scripts/generate-godoc.sh

# 2. Review changes
git diff docs/api/

# 3. Commit and push
git add docs/api/
git commit -m "docs: Update API documentation"
git push origin main

# 4. Tag release (triggers pkg.go.dev update)
git tag v1.0.0
git push origin v1.0.0
```

---

## Monitoring and Maintenance

### Health Checks

```bash
# Check pkg.go.dev status
curl -I https://pkg.go.dev/github.com/kousha/gometa

# Verify all pages load
for doc in docs/api/*.md; do
  echo "Checking $doc..."
  # Check for broken links
  grep -o 'http[s]*://[^)]*' "$doc" | while read url; do
    curl -I "$url" 2>&1 | grep "200 OK" || echo "BROKEN: $url"
  done
done
```

### Update Schedule

- **On Release**: Update pkg.go.dev (automatic via git tag)
- **Weekly**: Review and update examples
- **Monthly**: Check for broken links
- **Quarterly**: Full documentation review

### Analytics

Track documentation usage:

```javascript
// Add to GitHub Pages
<!-- Google Analytics -->
<script async src="https://www.googletagmanager.com/gtag/js?id=GA_MEASUREMENT_ID"></script>
<script>
  window.dataLayer = window.dataLayer || [];
  function gtag(){dataLayer.push(arguments);}
  gtag('js', new Date());
  gtag('config', 'GA_MEASUREMENT_ID');
</script>
```

---

## Best Practices

### Documentation URLs

- **Do**: Use stable URLs (pkg.go.dev, GitHub Pages)
- **Don't**: Link to raw GitHub files (URLs may change)

### Version Management

- **Do**: Tag releases (v1.0.0, v1.1.0)
- **Do**: Maintain version-specific docs
- **Don't**: Edit old version documentation

### Search Optimization

- **Do**: Use descriptive titles and headings
- **Do**: Include common search terms
- **Do**: Add metadata and keywords
- **Don't**: Use generic titles like "Documentation"

---

## Troubleshooting

### pkg.go.dev Not Updating

```bash
# Force refresh
curl "https://proxy.golang.org/github.com/kousha/gometa/@v/list"
curl "https://sum.golang.org/lookup/github.com/kousha/gometa@v1.0.0"

# Visit and click "Request"
open "https://pkg.go.dev/github.com/kousha/gometa"
```

### GitHub Pages 404

```bash
# Check branch exists
git branch -a | grep gh-pages

# Verify settings
# Go to: Settings → Pages → Source
# Should be: gh-pages branch, / (root)

# Check deployment
gh-pages: https://github.com/kousha/gometa/deployments
```

### Broken Links

```bash
# Find broken markdown links
find docs/api -name "*.md" -exec \
  grep -H '\[.*\](.*\.md)' {} \; | \
  while read line; do
    file=$(echo "$line" | cut -d: -f1)
    link=$(echo "$line" | grep -o '(.*\.md)' | tr -d '()')
    dir=$(dirname "$file")
    if [ ! -f "$dir/$link" ]; then
      echo "BROKEN: $file → $link"
    fi
  done
```

---

## Related Documents

- [API Review Checklist](API_REVIEW_CHECKLIST.md)
- [Documentation Standards](../standards/docs.md)
- [GitHub Pages Setup](https://docs.github.com/en/pages)
- [pkg.go.dev About](https://pkg.go.dev/about)

---

**Version**: 1.0
**Last Updated**: November 10, 2025
**Next Review**: December 10, 2025
