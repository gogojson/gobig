package project

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jay/dataform-cli/foundation/logger"
	"github.com/jay/dataform-cli/app/toolingapp/config"
	"gopkg.in/yaml.v3"
)

// Validator handles project validation
type Validator struct {
	log *logger.Logger
}

// ValidationResult contains the result of project validation
type ValidationResult struct {
	Valid    bool
	Errors   []ValidationError
	Warnings []ValidationWarning
}

// ValidationError represents a validation error
type ValidationError struct {
	Type        string
	Message     string
	File        string
	Line        int
	Column      int
	Severity    string
	Suggestion  string
}

// ValidationWarning represents a validation warning
type ValidationWarning struct {
	Type    string
	Message string
	File    string
	Line    int
	Column  int
}

// NewValidator creates a new project validator
func NewValidator(log *logger.Logger) *Validator {
	return &Validator{
		log: log,
	}
}

// Validate validates a Dataform project
func (v *Validator) Validate(ctx context.Context, projectDir string) (*ValidationResult, error) {
	result := &ValidationResult{
		Valid:    true,
		Errors:   []ValidationError{},
		Warnings: []ValidationWarning{},
	}

	// Check if it's a valid Dataform project
	if err := v.validateProjectStructure(projectDir, result); err != nil {
		return nil, fmt.Errorf("validating project structure: %w", err)
	}

	// Validate configuration files
	if err := v.validateConfigurationFiles(projectDir, result); err != nil {
		return nil, fmt.Errorf("validating configuration: %w", err)
	}

	// Validate SQLX files
	if err := v.validateSQLXFiles(projectDir, result); err != nil {
		return nil, fmt.Errorf("validating SQLX files: %w", err)
	}

	// Validate JavaScript includes
	if err := v.validateJavaScriptFiles(projectDir, result); err != nil {
		return nil, fmt.Errorf("validating JavaScript files: %w", err)
	}

	// Check for common issues
	v.checkCommonIssues(projectDir, result)

	// Set overall validity
	result.Valid = len(result.Errors) == 0

	v.log.Info(ctx, "validation completed",
		"errors", len(result.Errors),
		"warnings", len(result.Warnings),
		"valid", result.Valid)

	return result, nil
}

// IsValid returns true if the validation passed
func (r *ValidationResult) IsValid() bool {
	return r.Valid
}

// validateProjectStructure checks the basic project structure
func (v *Validator) validateProjectStructure(projectDir string, result *ValidationResult) error {
	// Check for dataform.json
	dataformPath := filepath.Join(projectDir, "dataform.json")
	if _, err := os.Stat(dataformPath); os.IsNotExist(err) {
		result.Errors = append(result.Errors, ValidationError{
			Type:       "missing_file",
			Message:    "dataform.json not found",
			File:       "dataform.json",
			Severity:   "error",
			Suggestion: "Run 'dataform-cli init' to create a new project",
		})
	}

	// Check for required directories
	requiredDirs := []string{"definitions"}
	for _, dir := range requiredDirs {
		dirPath := filepath.Join(projectDir, dir)
		if _, err := os.Stat(dirPath); os.IsNotExist(err) {
			result.Errors = append(result.Errors, ValidationError{
				Type:       "missing_directory",
				Message:    fmt.Sprintf("Required directory '%s' not found", dir),
				File:       dir,
				Severity:   "error",
				Suggestion: fmt.Sprintf("Create the '%s' directory", dir),
			})
		}
	}

	// Check for recommended directories
	recommendedDirs := []string{"includes", "docs"}
	for _, dir := range recommendedDirs {
		dirPath := filepath.Join(projectDir, dir)
		if _, err := os.Stat(dirPath); os.IsNotExist(err) {
			result.Warnings = append(result.Warnings, ValidationWarning{
				Type:    "missing_recommended_directory",
				Message: fmt.Sprintf("Recommended directory '%s' not found", dir),
				File:    dir,
			})
		}
	}

	return nil
}

// validateConfigurationFiles validates configuration files
func (v *Validator) validateConfigurationFiles(projectDir string, result *ValidationResult) error {
	// Validate dataform.json
	dataformPath := filepath.Join(projectDir, "dataform.json")
	if _, err := os.Stat(dataformPath); err == nil {
		if err := v.validateDataformJSON(dataformPath, result); err != nil {
			return fmt.Errorf("validating dataform.json: %w", err)
		}
	}

	// Validate workflow_settings.yaml
	workflowPath := filepath.Join(projectDir, "workflow_settings.yaml")
	if _, err := os.Stat(workflowPath); err == nil {
		if err := v.validateWorkflowSettings(workflowPath, result); err != nil {
			return fmt.Errorf("validating workflow_settings.yaml: %w", err)
		}
	}

	return nil
}

// validateDataformJSON validates the dataform.json file
func (v *Validator) validateDataformJSON(path string, result *ValidationResult) error {
	data, err := os.ReadFile(path)
	if err != nil {
		result.Errors = append(result.Errors, ValidationError{
			Type:     "file_read_error",
			Message:  fmt.Sprintf("Cannot read dataform.json: %v", err),
			File:     "dataform.json",
			Severity: "error",
		})
		return nil
	}

	var config config.DataformJSON
	if err := json.Unmarshal(data, &config); err != nil {
		result.Errors = append(result.Errors, ValidationError{
			Type:       "json_parse_error",
			Message:    fmt.Sprintf("Invalid JSON in dataform.json: %v", err),
			File:       "dataform.json",
			Severity:   "error",
			Suggestion: "Check JSON syntax and formatting",
		})
		return nil
	}

	// Validate required fields
	if config.Warehouse == "" {
		result.Errors = append(result.Errors, ValidationError{
			Type:       "missing_field",
			Message:    "warehouse field is required in dataform.json",
			File:       "dataform.json",
			Severity:   "error",
			Suggestion: "Add 'warehouse': 'bigquery' to dataform.json",
		})
	}

	if config.DefaultDatabase == "" {
		result.Warnings = append(result.Warnings, ValidationWarning{
			Type:    "missing_recommended_field",
			Message: "defaultDatabase field is recommended in dataform.json",
			File:    "dataform.json",
		})
	}

	return nil
}

// validateWorkflowSettings validates the workflow_settings.yaml file
func (v *Validator) validateWorkflowSettings(path string, result *ValidationResult) error {
	data, err := os.ReadFile(path)
	if err != nil {
		result.Errors = append(result.Errors, ValidationError{
			Type:     "file_read_error",
			Message:  fmt.Sprintf("Cannot read workflow_settings.yaml: %v", err),
			File:     "workflow_settings.yaml",
			Severity: "error",
		})
		return nil
	}

	var config config.WorkflowSettingsYAML
	if err := yaml.Unmarshal(data, &config); err != nil {
		result.Errors = append(result.Errors, ValidationError{
			Type:       "yaml_parse_error",
			Message:    fmt.Sprintf("Invalid YAML in workflow_settings.yaml: %v", err),
			File:       "workflow_settings.yaml",
			Severity:   "error",
			Suggestion: "Check YAML syntax and indentation",
		})
		return nil
	}

	return nil
}

// validateSQLXFiles validates SQLX files in the definitions directory
func (v *Validator) validateSQLXFiles(projectDir string, result *ValidationResult) error {
	definitionsDir := filepath.Join(projectDir, "definitions")
	
	return filepath.Walk(definitionsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip files we can't access
		}

		if !info.IsDir() && (strings.HasSuffix(path, ".sqlx") || strings.HasSuffix(path, ".sql")) {
			if err := v.validateSQLXFile(path, result); err != nil {
				v.log.Warn(context.Background(), "failed to validate SQLX file", "file", path, "err", err)
			}
		}

		return nil
	})
}

// validateSQLXFile validates a single SQLX file
func (v *Validator) validateSQLXFile(path string, result *ValidationResult) error {
	data, err := os.ReadFile(path)
	if err != nil {
		result.Errors = append(result.Errors, ValidationError{
			Type:     "file_read_error",
			Message:  fmt.Sprintf("Cannot read file: %v", err),
			File:     path,
			Severity: "error",
		})
		return nil
	}

	content := string(data)
	
	// Basic syntax checks
	if strings.Contains(content, "config {") {
		// Check for proper config block closing
		if !strings.Contains(content, "}") {
			result.Errors = append(result.Errors, ValidationError{
				Type:       "syntax_error",
				Message:    "Unclosed config block",
				File:       path,
				Severity:   "error",
				Suggestion: "Add closing '}' for config block",
			})
		}
	}

	// Check for common Dataform functions
	if strings.Contains(content, "${ref(") && !strings.Contains(content, ")}") {
		result.Warnings = append(result.Warnings, ValidationWarning{
			Type:    "potential_syntax_error",
			Message: "Possible unclosed ref() function",
			File:    path,
		})
	}

	return nil
}

// validateJavaScriptFiles validates JavaScript files in the includes directory
func (v *Validator) validateJavaScriptFiles(projectDir string, result *ValidationResult) error {
	includesDir := filepath.Join(projectDir, "includes")
	
	// Skip if includes directory doesn't exist
	if _, err := os.Stat(includesDir); os.IsNotExist(err) {
		return nil
	}

	return filepath.Walk(includesDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip files we can't access
		}

		if !info.IsDir() && strings.HasSuffix(path, ".js") {
			if err := v.validateJavaScriptFile(path, result); err != nil {
				v.log.Warn(context.Background(), "failed to validate JS file", "file", path, "err", err)
			}
		}

		return nil
	})
}

// validateJavaScriptFile validates a single JavaScript file
func (v *Validator) validateJavaScriptFile(path string, result *ValidationResult) error {
	data, err := os.ReadFile(path)
	if err != nil {
		result.Errors = append(result.Errors, ValidationError{
			Type:     "file_read_error",
			Message:  fmt.Sprintf("Cannot read file: %v", err),
			File:     path,
			Severity: "error",
		})
		return nil
	}

	content := string(data)
	
	// Basic JavaScript syntax checks
	openBraces := strings.Count(content, "{")
	closeBraces := strings.Count(content, "}")
	
	if openBraces != closeBraces {
		result.Warnings = append(result.Warnings, ValidationWarning{
			Type:    "potential_syntax_error",
			Message: "Mismatched braces in JavaScript file",
			File:    path,
		})
	}

	return nil
}

// checkCommonIssues checks for common project issues
func (v *Validator) checkCommonIssues(projectDir string, result *ValidationResult) {
	// Check for empty definitions directory
	definitionsDir := filepath.Join(projectDir, "definitions")
	if entries, err := os.ReadDir(definitionsDir); err == nil && len(entries) == 0 {
		result.Warnings = append(result.Warnings, ValidationWarning{
			Type:    "empty_directory",
			Message: "definitions directory is empty",
			File:    "definitions/",
		})
	}

	// Check for .dataform-cli.yaml
	toolConfigPath := filepath.Join(projectDir, ".dataform-cli.yaml")
	if _, err := os.Stat(toolConfigPath); os.IsNotExist(err) {
		result.Warnings = append(result.Warnings, ValidationWarning{
			Type:    "missing_tool_config",
			Message: "No .dataform-cli.yaml found - using default settings",
			File:    ".dataform-cli.yaml",
		})
	}
}