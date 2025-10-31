# Generator Plugin Example

A demonstration plugin showing how to implement code generation functionality using Go templates.

## Overview

The Generator Plugin provides template-based code generation with built-in and custom templates.

## Features

- **Built-in Templates**: Struct, interface, and handler generation
- **Custom Templates**: Support for inline Go templates
- **File Output**: Writes generated code to files
- **Multiple Formats**: Go, JSON, YAML support
- **Generation Tracking**: Counts total generations performed

## Built-in Templates

### Struct Generation
```json
{
  "template": "struct",
  "data": {
    "Package": "models",
    "Name": "User",
    "Fields": [
      {"Name": "ID", "Type": "int", "JsonTag": "id"},
      {"Name": "Email", "Type": "string", "JsonTag": "email"}
    ]
  },
  "output": "user.go"
}
```

### Interface Generation
```json
{
  "template": "interface",
  "data": {
    "Package": "services",
    "Name": "UserService",
    "Methods": [
      {"Name": "GetUser", "Params": "id int", "Returns": "(*User, error)"}
    ]
  },
  "output": "service.go"
}
```

### Handler Generation
```json
{
  "template": "handler",
  "data": {
    "Package": "handlers",
    "Name": "Login"
  },
  "output": "login_handler.go"
}
```

## Testing

```bash
go test -v -race ./...
```

All 12 tests pass with race detection in 1.0s.

## License

Part of the GoMeta project.
