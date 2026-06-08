# Go Hot Reload Setup

This project is configured with Air for hot reload during development.

## Air

Air is a tool to automatically restart your Go application when source files are modified.

### Installation

If you haven't installed Air yet:

```bash
go install github.com/air-verse/air@latest
```

### Running with Air

1. **Using the batch file** (recommended for Windows):
   ```bash
   dev_run.bat
   ```

2. **Directly with Air**:
   ```bash
   air
   ```

3. **With custom configuration**:
   ```bash
   air -c .air.toml
   ```

### Configuration

The `.air.toml` file contains the configuration for Air:

- **Build**: Configures how the Go application is built and run
- **Watch**: Watches for file changes in `.go`, `.tpl`, `.tmpl`, and `.html` files
- **Exclude**: Excludes directories like `vendor`, `testdata`, `node_modules`, etc.
- **Color**: Customizes the output colors for better readability

### Features

- **Hot Reload**: Automatically restarts the application when code changes
- **File Watching**: Watches for changes in specified file extensions
- **Build Error Logging**: Logs compilation errors to `build-errors.log`
- **Graceful Shutdown**: Supports graceful shutdown on restart

### Development Workflow

1. Run `dev_run.bat` or `air`
2. Make changes to your Go files
3. Air will automatically detect changes and rebuild/restart the application
4. Check the console output for any build errors or successful restarts

### Troubleshooting

- If Air doesn't detect changes, check the `.air.toml` configuration
- Ensure your Go files are in the include_ext patterns (defaults to `.go`)
- Check if any excluded directories are preventing file watching