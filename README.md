# GoMeta-HTTP

## Configuration Validation

GoMeta includes comprehensive configuration validation to ensure correctness before startup. The validation system:

- Validates required fields and enum values
- Checks directory existence and permissions
- Enforces business rules (e.g., generated directory cannot equal models directory)
- Provides detailed error messages with suggested fixes

### Quick Start

```bash
# Create required directories
mkdir -p app generated templates plugins

# Run with default configuration
./bin/gometa
```

### Configuration Example

```yaml
project:
  name: "my-project"
  module: "github.com/user/project"
  root: "."

paths:
  models: "./app"
  generated: "./generated"
  templates: "./templates"
  plugins: "./plugins"

logging:
  level: "info"    # debug, info, warn, error
  format: "text"   # text, json
  output: "stdout" # stdout, stderr

plugins:
  enabled: false
  autoload: false
```

For detailed validation documentation, see [VALIDATION.md](VALIDATION.md).
