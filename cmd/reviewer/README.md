---
title: "reviewer - Continuous Pull Request Review Agent"
type: "tool-readme"
description: "Continuous code review agent that automatically monitors and reviews all pull requests in GoMeta-HTTP repository with state management and GitHub integration"
status: "published"
created: "2025-10-01"
updated: "2025-11-04"
tags:
  - "automation"
  - "code-review"
  - "pr-monitoring"
  - "ci-cd"
  - "tool"
audience:
  - "developers"
  - "devops"
structure:
  has_toc: true
  has_code_examples: true
coverage: "Complete documentation for automated PR review agent with setup, usage, and configuration"
language: "go"
complexity: "intermediate"
version: "1.0"
last_updated: "2025-11-04"
---

# reviewer - Continuous Pull Request Review Agent

`reviewer` is a continuous code review agent that automatically monitors and reviews all pull requests in the GoMeta-HTTP repository. It operates in an infinite loop, checking for new or updated PRs every 10 minutes and conducting comprehensive code reviews.

## Features

- **Continuous Monitoring**: Checks for new/updated PRs every 10 minutes
- **State Management**: Tracks reviewed commits to avoid duplicate reviews
- **Automated Testing**: Runs full test suite on every PR
- **Code Quality Checks**: Analyzes code for style, bugs, security issues
- **GitHub Integration**: Submits reviews directly to GitHub PRs
- **Smart Review**: Only reviews when PR is new or updated

## Installation

```bash
go build -o reviewer ./cmd/reviewer
```

## Usage

### Continuous Mode (Default)

Run indefinitely, checking PRs every 10 minutes:

```bash
./reviewer
```

### Run Once Mode

Review all open PRs once and exit:

```bash
./reviewer -once
```

### Custom Check Interval

```bash
./reviewer -interval=5m  # Check every 5 minutes
```

### Dry Run Mode

Analyze PRs but don't submit reviews:

```bash
./reviewer -dry-run
```

### Custom State File

```bash
./reviewer -state=/path/to/state.json
```

## Command Line Options

- `-once` - Run once and exit (default: false, runs continuously)
- `-interval` - Check interval for continuous mode (default: 10m)
- `-dry-run` - Analyze but don't submit reviews (default: false)
- `-state` - Path to state file (default: `~/.tmp/review_state.json`)
- `-repo` - GitHub repository (default: `iRavenIO/GoMeta-HTTP`)
- `-version` - Show version information

## How It Works

### The Review Loop

```
┌─────────────────────────────────────┐
│  Phase 1: Fetch & Filter PRs        │
│  - Query GitHub API for open PRs    │
│  - Compare HEAD commits with state  │
│  - Build review queue               │
└──────────────┬──────────────────────┘
               │
               ▼
┌─────────────────────────────────────┐
│  Phase 2: Execute Reviews           │
│  1. Checkout PR branch              │
│  2. Run test suite (go test -race)  │
│  3. Analyze changed files           │
│  4. Check code quality              │
│  5. Collect findings                │
└──────────────┬──────────────────────┘
               │
               ▼
┌─────────────────────────────────────┐
│  Phase 3: Submit & Update           │
│  - Submit review to GitHub          │
│  - Update state file                │
│  - Mark PR as reviewed              │
└──────────────┬──────────────────────┘
               │
               ▼
┌─────────────────────────────────────┐
│  Phase 4: Sleep or Repeat           │
│  - If reviews done: sleep 10min     │
│  - If new work: loop immediately    │
└─────────────────────────────────────┘
```

### State Management

The reviewer maintains a state file (`~/.tmp/review_state.json`) that tracks the last reviewed commit for each PR:

```json
{
  "reviewed": {
    "201": "abc123def456...",
    "200": "789ghi012jkl..."
  }
}
```

A PR needs review if:
1. It's not in the state file (new PR)
2. The HEAD commit differs from the stored commit (PR updated)

### Review Process

For each PR, the reviewer:

1. **Validates Tests**
   ```bash
   go test -race ./...
   ```
   If tests fail, submits "REQUEST_CHANGES" review immediately

2. **Analyzes Code**
   - Architectural compliance
   - Code quality & style
   - Error handling patterns
   - Security vulnerabilities
   - Test coverage & quality

3. **Collects Findings**
   - Critical issues (blocking)
   - High priority issues (should fix)
   - Medium suggestions (nice to have)

4. **Submits Review**
   - APPROVE: No issues found, all checks pass
   - REQUEST_CHANGES: Critical or high priority issues
   - COMMENT: Minor suggestions only

## Review Criteria

Based on project standards from:
- `WORKFLOWS.md` - Code Review Workflow
- `STANDARDS.md` - Quality Gates
- `CLAUDE.md` - Go Coding Standards

### Architectural Compliance

- ✅ Follows established architecture patterns
- ✅ No circular dependencies
- ✅ Module interfaces correctly implemented
- ✅ Proper package organization

### Code Quality

- ✅ Readable and maintainable
- ✅ Follows Go idioms
- ✅ No code smells
- ✅ Passes `golangci-lint`
- ✅ Cyclomatic complexity < 10

### Testing

- ✅ Test coverage >= 80%
- ✅ Meaningful tests (not just for coverage)
- ✅ Edge cases covered
- ✅ Table-driven tests where appropriate

### Error Handling

- ✅ Errors wrapped with context: `fmt.Errorf("msg: %w", err)`
- ✅ Clear, actionable error messages
- ✅ No silent error swallowing

### Security

- ✅ No SQL injection
- ✅ No command injection
- ✅ Input validation
- ✅ No sensitive data in logs

## Review Output

### Approve Review Example

```markdown
## ✅ Code Review Approved

All checks passed:
- ✅ Tests passing
- ✅ No architectural violations
- ✅ Code quality meets standards
- ✅ No security concerns

This PR is ready to merge.

---
🤖 Automated Code Review by reviewer v1.0.0
```

### Request Changes Example

```markdown
## Code Review Findings

Found 3 issues requiring attention:
- 🔴 Critical: 1
- 🟠 High: 2

Please address these issues before merging.

### 🔴 Critical Issues

- **modules/parser/parser.go**: Race condition detected in concurrent access to shared map

### 🟠 High Priority Issues

- **modules/generator/generator.go**: Error not wrapped with context
- **core/registry.go**: Missing test coverage for error path

---
🤖 Automated Code Review by reviewer v1.0.0
```

## Running as a Service

### systemd Service (Linux)

Create `/etc/systemd/system/gometa-reviewer.service`:

```ini
[Unit]
Description=GoMeta PR Reviewer Agent
After=network.target

[Service]
Type=simple
User=reviewer
WorkingDirectory=/home/reviewer/gometa
ExecStart=/home/reviewer/gometa/reviewer
Restart=always
RestartSec=60

[Install]
WantedBy=multi-user.target
```

Enable and start:

```bash
sudo systemctl enable gometa-reviewer
sudo systemctl start gometa-reviewer
sudo systemctl status gometa-reviewer
```

### Docker Container

```dockerfile
FROM golang:1.22

WORKDIR /app
COPY . .
RUN go build -o reviewer ./cmd/reviewer

CMD ["./reviewer"]
```

Build and run:

```bash
docker build -t gometa-reviewer .
docker run -d --name reviewer gometa-reviewer
```

### Kubernetes CronJob

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: gometa-reviewer
spec:
  schedule: "*/10 * * * *"
  jobTemplate:
    spec:
      template:
        spec:
          containers:
          - name: reviewer
            image: gometa-reviewer:latest
            args: ["-once"]
          restartPolicy: OnFailure
```

## Environment Setup

The reviewer requires:

1. **GitHub CLI** (`gh`) installed and authenticated:
   ```bash
   gh auth login
   ```

2. **Git** configured with credentials

3. **Go 1.22+** for running tests

4. **Write access** to the repository (for submitting reviews)

## Troubleshooting

### Reviewer Not Finding PRs

```bash
# Check GitHub authentication
gh auth status

# Manually fetch PRs to test
gh pr list --repo iRavenIO/GoMeta-HTTP
```

### State File Issues

```bash
# View current state
cat ~/.tmp/review_state.json

# Reset state (will re-review all PRs)
rm ~/.tmp/review_state.json
./reviewer -once
```

### Review Submission Fails

```bash
# Check repository access
gh repo view iRavenIO/GoMeta-HTTP

# Test review submission manually
gh pr review 201 --approve --body "Test review"
```

## Development

### Project Structure

```
cmd/reviewer/
├── README.md           # This file
├── main.go             # Entry point & continuous loop
├── state.go            # State management
├── fetcher.go          # GitHub API integration
├── analyzer.go         # Code review analysis
└── reviewer.go         # Review submission
```

### Adding New Review Checks

Edit `analyzer.go` and add a new check function:

```go
// checkMyNewRule checks for my custom rule
func checkMyNewRule(filePath string) []ReviewComment {
    var comments []ReviewComment

    // Implement your check logic

    return comments
}
```

Then call it from `analyzeFile()`:

```go
comments = append(comments, checkMyNewRule(filePath)...)
```

### Testing

```bash
# Test in dry-run mode
./reviewer -once -dry-run

# Test on specific PR
gh pr checkout 201
go test -race ./...
```

## Limitations

Current implementation:
- ✅ Continuous monitoring
- ✅ State tracking
- ✅ Test execution
- ✅ Basic code analysis
- ⚠️ Limited AST parsing (placeholder)
- ⚠️ Limited inline comments (posts as PR comments)

Future enhancements:
- Use `go/parser` for deep AST analysis
- Proper inline comments with line numbers
- Machine learning for pattern detection
- Custom rules engine
- Integration with external tools (SonarQube, etc.)

## Security

The reviewer requires:
- Read access to fetch PRs
- Write access to submit reviews
- GitHub token with `repo` scope

**Never commit the state file or credentials to the repository.**

## Contributing

When contributing to the reviewer:

1. Follow Go conventions
2. Add tests for new checks
3. Update this README
4. Test with `-dry-run` before deploying

## License

Part of the GoMeta project.

## Version

Current version: 1.0.0

---

**Generated by:** GoMeta Development Team
**Last Updated:** 2025-11-02
**Documentation Status:** Complete
