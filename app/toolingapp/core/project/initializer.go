package project

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jay/dataform-cli/foundation/logger"
	"github.com/jay/dataform-cli/app/toolingapp/config"
	"gopkg.in/yaml.v3"
)

// Initializer handles project initialization
type Initializer struct {
	log *logger.Logger
}

// InitOptions contains options for project initialization
type InitOptions struct {
	ProjectName     string
	Template        string
	BigQueryProject string
	Location        string
	GitInit         bool
	Directory       string
}

// NewInitializer creates a new project initializer
func NewInitializer(log *logger.Logger) *Initializer {
	return &Initializer{
		log: log,
	}
}

// Initialize creates a new Dataform project
func (i *Initializer) Initialize(ctx context.Context, opts InitOptions) error {
	projectDir := opts.Directory
	if opts.ProjectName != "" {
		projectDir = filepath.Join(opts.Directory, opts.ProjectName)
	}

	// Create project directory
	if err := os.MkdirAll(projectDir, 0755); err != nil {
		return fmt.Errorf("creating project directory: %w", err)
	}

	// Create project structure
	if err := i.createProjectStructure(projectDir); err != nil {
		return fmt.Errorf("creating project structure: %w", err)
	}

	// Create configuration files
	if err := i.createConfigFiles(ctx, projectDir, opts); err != nil {
		return fmt.Errorf("creating config files: %w", err)
	}

	// Create template files
	if err := i.createTemplateFiles(projectDir, opts.Template); err != nil {
		return fmt.Errorf("creating template files: %w", err)
	}

	// Initialize git repository if requested
	if opts.GitInit {
		if err := i.initGit(projectDir); err != nil {
			i.log.Warn(ctx, "git initialization failed", "err", err)
		}
	}

	i.log.Info(ctx, "project initialized", 
		"directory", projectDir,
		"template", opts.Template,
		"bigquery_project", opts.BigQueryProject)

	return nil
}

// createProjectStructure creates the basic Dataform project structure
func (i *Initializer) createProjectStructure(projectDir string) error {
	dirs := []string{
		"definitions",
		"includes",
		"docs", // Added docs directory
	}

	for _, dir := range dirs {
		dirPath := filepath.Join(projectDir, dir)
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			return fmt.Errorf("creating directory %s: %w", dir, err)
		}
	}

	return nil
}

// createConfigFiles creates the necessary configuration files
func (i *Initializer) createConfigFiles(ctx context.Context, projectDir string, opts InitOptions) error {
	// Create dataform.json
	dataformConfig := config.DataformJSON{
		Warehouse:       "bigquery",
		DefaultDatabase: opts.BigQueryProject,
		DefaultLocation: opts.Location,
		Vars:            make(map[string]interface{}),
	}

	dataformPath := filepath.Join(projectDir, "dataform.json")
	if err := i.writeJSONFile(dataformPath, dataformConfig); err != nil {
		return fmt.Errorf("creating dataform.json: %w", err)
	}

	// Create workflow_settings.yaml
	workflowConfig := config.WorkflowSettingsYAML{
		DefaultProject:  opts.BigQueryProject,
		DefaultLocation: opts.Location,
		TimeZone:        "UTC",
		Vars:            make(map[string]string),
	}

	workflowPath := filepath.Join(projectDir, "workflow_settings.yaml")
	if err := i.writeYAMLFile(workflowPath, workflowConfig); err != nil {
		return fmt.Errorf("creating workflow_settings.yaml: %w", err)
	}

	// Create .dataform-cli.yaml (tool-specific config)
	toolConfig := config.ToolConfigYAML{
		Editor: config.EditorConfig{
			DefaultMode:  "auto",
			SyntaxCheck:  true,
			AutoComplete: true,
		},
		Execution: config.ExecutionConfig{
			DefaultConcurrency: 5,
			TimeoutSeconds:     1800, // 30 minutes
			RetryAttempts:      3,
			ProgressDisplay:    "detailed",
		},
		BigQuery: config.BigQueryConfig{
			Project:    opts.BigQueryProject,
			Location:   opts.Location,
			MaxRetries: 3,
			Timeout:    300, // 5 minutes
		},
	}

	toolConfigPath := filepath.Join(projectDir, ".dataform-cli.yaml")
	if err := i.writeYAMLFile(toolConfigPath, toolConfig); err != nil {
		return fmt.Errorf("creating tool config: %w", err)
	}

	// Create .gitignore
	gitignoreContent := `# Dataform CLI cache
.dataform-cli-cache/

# Compiled SQL
compiled/

# Logs
*.log

# OS files
.DS_Store
Thumbs.db

# IDE files
.vscode/
.idea/
*.swp
*.swo
*~

# Temporary files
*.tmp
*.temp
`

	gitignorePath := filepath.Join(projectDir, ".gitignore")
	if err := os.WriteFile(gitignorePath, []byte(gitignoreContent), 0644); err != nil {
		return fmt.Errorf("creating .gitignore: %w", err)
	}

	return nil
}

// createTemplateFiles creates template-specific files
func (i *Initializer) createTemplateFiles(projectDir, template string) error {
	switch template {
	case "minimal":
		return i.createMinimalTemplate(projectDir)
	case "standard":
		return i.createStandardTemplate(projectDir)
	case "advanced":
		return i.createAdvancedTemplate(projectDir)
	default:
		return fmt.Errorf("unknown template: %s", template)
	}
}

// createMinimalTemplate creates minimal template files
func (i *Initializer) createMinimalTemplate(projectDir string) error {
	// Create a simple example table
	exampleSQL := `config { type: "table" }

SELECT 
  1 as id,
  'Hello, Dataform!' as message
`

	examplePath := filepath.Join(projectDir, "definitions", "example.sqlx")
	return os.WriteFile(examplePath, []byte(exampleSQL), 0644)
}

// createStandardTemplate creates standard template files
func (i *Initializer) createStandardTemplate(projectDir string) error {
	// Create minimal template first
	if err := i.createMinimalTemplate(projectDir); err != nil {
		return err
	}

	// Add more examples
	examples := map[string]string{
		"definitions/staging_users.sqlx": `config { 
  type: "table",
  schema: "staging",
  description: "Staging table for user data"
}

SELECT 
  user_id,
  email,
  created_at,
  updated_at
FROM ${ref('raw_users')}
WHERE email IS NOT NULL
`,
		"definitions/user_metrics.sqlx": `config { 
  type: "view",
  description: "User engagement metrics"
}

SELECT 
  user_id,
  COUNT(*) as total_events,
  MIN(event_date) as first_event_date,
  MAX(event_date) as last_event_date
FROM ${ref('staging_events')}
GROUP BY user_id
`,
		"definitions/assertions/user_email_unique.sqlx": `config { type: "assertion" }

SELECT user_id
FROM ${ref('staging_users')}
GROUP BY email
HAVING COUNT(*) > 1
`,
		"includes/constants.js": `const SCHEMAS = {
  RAW: "raw",
  STAGING: "staging", 
  MARTS: "marts"
};

const formatDate = (date) => {
  return date.toISOString().split('T')[0];
};

module.exports = { SCHEMAS, formatDate };
`,
	}

	for filePath, content := range examples {
		fullPath := filepath.Join(projectDir, filePath)
		
		// Ensure directory exists
		dir := filepath.Dir(fullPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("creating directory for %s: %w", filePath, err)
		}

		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			return fmt.Errorf("creating %s: %w", filePath, err)
		}
	}

	return nil
}

// createAdvancedTemplate creates advanced template files
func (i *Initializer) createAdvancedTemplate(projectDir string) error {
	// Create standard template first
	if err := i.createStandardTemplate(projectDir); err != nil {
		return err
	}

	// Add advanced examples (incremental tables, etc.)
	advancedExamples := map[string]string{
		"definitions/incremental_events.sqlx": `config { 
  type: "incremental",
  schema: "staging",
  description: "Incremental events table"
}

SELECT 
  event_id,
  user_id,
  event_type,
  event_date,
  properties
FROM ${ref('raw_events')}

-- Incremental condition would be added here
-- ${ when(incremental(), "WHERE event_date > (SELECT MAX(event_date) FROM " + self() + ")") }
`,
		"definitions/operations/daily_cleanup.sqlx": `config { 
  type: "operations",
  description: "Daily cleanup operation"
}

DELETE FROM ${ref('staging_events')}
WHERE event_date < DATE_SUB(CURRENT_DATE(), INTERVAL 30 DAY)
`,
	}

	for filePath, content := range advancedExamples {
		fullPath := filepath.Join(projectDir, filePath)
		
		// Ensure directory exists
		dir := filepath.Dir(fullPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("creating directory for %s: %w", filePath, err)
		}

		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			return fmt.Errorf("creating %s: %w", filePath, err)
		}
	}

	return nil
}

// initGit initializes a git repository
func (i *Initializer) initGit(projectDir string) error {
	// Simple git init - in a real implementation, you'd use go-git library
	// For now, just create a .git directory to indicate git initialization
	gitDir := filepath.Join(projectDir, ".git")
	return os.MkdirAll(gitDir, 0755)
}

// Helper methods
func (i *Initializer) writeJSONFile(path string, data interface{}) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling JSON: %w", err)
	}

	return os.WriteFile(path, jsonData, 0644)
}

func (i *Initializer) writeYAMLFile(path string, data interface{}) error {
	yamlData, err := yaml.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshaling YAML: %w", err)
	}

	return os.WriteFile(path, yamlData, 0644)
}