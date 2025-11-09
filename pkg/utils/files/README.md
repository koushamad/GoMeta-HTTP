# files Package

File and directory manipulation utilities for GoMeta.

## Features

- **Existence Checks**: `Exists()`, `IsFile()`, `IsDir()`, `IsEmpty()`
- **File Operations**: `Copy()`, `Move()`, `Remove()`, `WriteFile()`, `AppendFile()`
- **Directory Operations**: `EnsureDir()`, `EnsureFile()`
- **Path Manipulation**: `AbsPath()`, `RelPath()`, `Extension()`, `Join()`, etc.
- **Backup Management**: `Backup()`, `RestoreBackup()`, `CleanBackups()`

## Usage Examples

```go
import "github.com/kousha/gometa/pkg/utils/files"

// Check existence
if files.Exists("/path/to/file") {
    fmt.Println("File exists")
}

// Ensure directory exists
files.EnsureDir("/path/to/directory")

// Write file with auto-created directories
files.WriteFile("/path/to/file.txt", []byte("content"))

// Copy file
files.Copy("/src/file.txt", "/dst/file.txt")

// Create backup
backupPath, _ := files.Backup("/path/to/file.txt", files.BackupTimestamp)

// Path manipulation
ext := files.Extension("/path/to/file.txt") // ".txt"
base := files.WithoutExtension("/path/to/file.txt") // "/path/to/file"
```

See godoc for complete API documentation.
