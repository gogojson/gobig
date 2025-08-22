# DataForm CLI

A comprehensive CLI tool for editing and executing BigQuery Dataform files in Go.

## Overview

DataForm CLI is designed for data engineers and analytics professionals who need efficient, powerful tooling for their data transformation workflows. It provides a complete development environment for BigQuery Dataform projects with advanced editing, compilation, and execution capabilities.

## Features

### 🏗️ Project Management
- **Project Initialization**: Create new projects with customizable templates
- **Structure Validation**: Comprehensive project structure and configuration validation
- **Multiple Templates**: Minimal, standard, and advanced project templates

### ✏️ Advanced Editing
- **Hybrid Editor System**: External editor integration + built-in terminal editor
- **Syntax Highlighting**: Full support for SQL, SQLX, and JavaScript
- **Real-time Validation**: Immediate feedback on syntax and dependency errors
- **Auto-completion**: Smart completion for Dataform functions and references

### ⚡ Intelligent Compilation
- **SQLX Processing**: Convert SQLX templates to standard SQL using JavaScript
- **Dependency Resolution**: Automatic dependency graph construction and validation
- **Watch Mode**: Auto-compilation on file changes
- **Incremental Compilation**: Only recompile changed files and dependencies

### 🚀 BigQuery Execution
- **Parallel Execution**: Intelligent job scheduling and parallel execution
- **Execution Strategies**: Full, incremental, tagged, and file-specific execution
- **Real-time Monitoring**: Progress tracking with detailed execution status
- **Error Recovery**: Automatic retries and comprehensive error reporting

### 🔧 Configuration Management
- **Profile System**: Multiple BigQuery environment profiles
- **Secure Credentials**: OS keychain integration for credential storage
- **Configuration Hierarchy**: Global, project, and profile-specific settings
- **Cross-platform**: Consistent behavior on Linux, macOS, and Windows

## Installation

### From Source
```bash
git clone https://github.com/jay/dataform-cli.git
cd dataform-cli
make build
sudo cp bin/dataform-cli /usr/local/bin/
```

### Using Go
```bash
go install github.com/jay/dataform-cli@latest
```

## Quick Start

### 1. Initialize a New Project
```bash
# Create a new standard Dataform project
dataform-cli init my-analytics-project \
  --template=standard \
  --bigquery-project=my-bq-project \
  --location=US

cd my-analytics-project
```

### 2. Validate Project Structure
```bash
# Check project configuration and structure
dataform-cli validate
```

### 3. Create and Edit Files
```bash
# Create a new table transformation
dataform-cli create table user_metrics

# Edit with integrated editor
dataform-cli edit definitions/user_metrics.sqlx
```

### 4. Compile and Execute
```bash
# Compile SQLX to SQL
dataform-cli compile

# Execute in BigQuery (dry run first)
dataform-cli run --dry-run

# Execute transformations
dataform-cli run
```

## Commands

### Project Management
```bash
dataform-cli init [project-name]              # Initialize new project
dataform-cli validate                         # Validate project structure
dataform-cli status                           # Show project status & health
```

### File Operations
```bash
dataform-cli edit <file-path>                 # Edit file with integrated editor
dataform-cli create <type> <name>             # Create new file from template
dataform-cli list [--type sql|sqlx|js]        # List project files
dataform-cli search <pattern>                 # Search across files
```

### Development Workflow
```bash
dataform-cli compile [file-pattern]           # Compile SQLX to SQL
dataform-cli watch                            # Watch & auto-compile changes
dataform-cli diff [file]                      # Show compilation differences
```

### Execution & Testing
```bash
dataform-cli run [targets...] [--dry-run]     # Execute transformations
dataform-cli test [pattern]                   # Run assertions/tests
dataform-cli query <sql>                      # Execute ad-hoc BigQuery SQL
```

### Configuration
```bash
dataform-cli config get|set|list              # Manage configuration
dataform-cli profiles list|create|switch      # Manage BigQuery profiles
```

## Configuration

### Global Configuration
The CLI stores global configuration in `~/.dataform-cli/config.yaml`:

```yaml
defaultProfile: production
editor:
  defaultMode: auto
  syntaxCheck: true
  autoComplete: true
execution:
  defaultConcurrency: 5
  timeoutSeconds: 1800
```

### Project Configuration
Each project can have local configuration in `.dataform-cli.yaml`:

```yaml
editor:
  defaultMode: external
  command: code
  args: ["-w"]
execution:
  defaultConcurrency: 3
bigquery:
  project: my-project
  location: US
```

### Profiles
Manage multiple BigQuery environments with profiles:

```bash
# Create a new profile
dataform-cli profiles create staging \
  --bigquery-project=my-staging-project \
  --location=US \
  --dataset=staging

# Switch between profiles
dataform-cli profiles switch staging
dataform-cli profiles switch production
```

## Architecture

The project follows a clean architecture pattern inspired by enterprise Go services:

```
dataform-cli/
├── cmd/                    # CLI commands (Cobra framework)
├── internal/               # Private application code
│   ├── core/              # Core business logic
│   │   ├── project/       # Project management
│   │   ├── compiler/      # SQLX compilation
│   │   ├── executor/      # BigQuery execution
│   │   └── editor/        # File editing
│   ├── config/            # Configuration management
│   ├── errors/            # Error handling
│   └── bigquery/          # BigQuery integration
├── business/              # Business domain logic
├── foundation/            # Foundational packages
│   ├── logger/            # Structured logging
│   ├── keystore/          # Credential management
│   └── otel/              # Observability
└── pkg/                   # Public API packages
```

## Development

### Prerequisites
- Go 1.21+
- BigQuery access
- Git

### Setup Development Environment
```bash
# Install development tools
make dev-setup

# Run tests
make test

# Build and test
make build
./bin/dataform-cli --help
```

### Running Tests
```bash
# Run all tests
make test

# Run tests with race detection
make test-race

# Run tests with coverage
make test-cover
```

### Example Development Workflow
```bash
# Create example project
make example-init

# Validate example project  
make example-validate

# Compile example project
make example-compile

# Clean up
make example-clean
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Run tests (`make test`)
5. Commit your changes (`git commit -m 'Add amazing feature'`)
6. Push to the branch (`git push origin feature/amazing-feature`)
7. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Roadmap

- [ ] **Phase 1**: Core CLI framework and project management
- [ ] **Phase 2**: SQLX compilation engine with JavaScript support
- [ ] **Phase 3**: BigQuery integration and execution engine  
- [ ] **Phase 4**: Advanced editor integration with syntax highlighting
- [ ] **Phase 5**: Performance optimization and advanced features

## Support

- 📖 [Documentation](./docs/)
- 🐛 [Issues](https://github.com/jay/dataform-cli/issues)
- 💬 [Discussions](https://github.com/jay/dataform-cli/discussions)

---

Built with ❤️ for the data engineering community.