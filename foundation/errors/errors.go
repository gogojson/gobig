package errors

import (
	"errors"
	"fmt"
)

// ErrorCategory represents the 8-category error classification system
type ErrorCategory string

const (
	// Configuration errors - issues with settings, files, or environment
	CategoryConfiguration ErrorCategory = "configuration"
	
	// Compilation errors - SQLX/SQL parsing and compilation issues
	CategoryCompilation ErrorCategory = "compilation"
	
	// Runtime errors - errors during execution
	CategoryRuntime ErrorCategory = "runtime"
	
	// Validation errors - project structure, syntax, or semantic validation
	CategoryValidation ErrorCategory = "validation"
	
	// System errors - file system, OS, or infrastructure issues
	CategorySystem ErrorCategory = "system"
	
	// User errors - invalid input or user action
	CategoryUser ErrorCategory = "user"
	
	// Network errors - connectivity, API, or network-related issues
	CategoryNetwork ErrorCategory = "network"
	
	// Authentication errors - BigQuery auth, credentials, or permissions
	CategoryAuthentication ErrorCategory = "authentication"
)

// ErrorSeverity represents the severity level of an error
type ErrorSeverity string

const (
	SeverityCritical ErrorSeverity = "critical" // System cannot continue
	SeverityHigh     ErrorSeverity = "high"     // Major functionality affected
	SeverityMedium   ErrorSeverity = "medium"   // Minor functionality affected
	SeverityLow      ErrorSeverity = "low"      // Warning or informational
)

// DataformError represents a structured error with category and context
type DataformError struct {
	Category    ErrorCategory
	Severity    ErrorSeverity
	Code        string
	Message     string
	Details     string
	Cause       error
	Recoverable bool
	UserAction  string // Suggested action for the user
}

// Error implements the error interface
func (e *DataformError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s:%s] %s: %v", e.Category, e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s:%s] %s", e.Category, e.Code, e.Message)
}

// Unwrap returns the underlying error
func (e *DataformError) Unwrap() error {
	return e.Cause
}

// Is checks if the error matches the target error
func (e *DataformError) Is(target error) bool {
	if target == nil {
		return false
	}
	
	var df *DataformError
	if errors.As(target, &df) {
		return e.Category == df.Category && e.Code == df.Code
	}
	
	return errors.Is(e.Cause, target)
}

// NewError creates a new DataformError
func NewError(category ErrorCategory, code, message string) *DataformError {
	return &DataformError{
		Category:    category,
		Severity:    SeverityMedium,
		Code:        code,
		Message:     message,
		Recoverable: true,
	}
}

// NewCriticalError creates a critical error
func NewCriticalError(category ErrorCategory, code, message string, cause error) *DataformError {
	return &DataformError{
		Category:    category,
		Severity:    SeverityCritical,
		Code:        code,
		Message:     message,
		Cause:       cause,
		Recoverable: false,
	}
}

// WithCause adds a cause to an existing error
func (e *DataformError) WithCause(cause error) *DataformError {
	e.Cause = cause
	return e
}

// WithDetails adds details to an existing error
func (e *DataformError) WithDetails(details string) *DataformError {
	e.Details = details
	return e
}

// WithUserAction adds a suggested user action
func (e *DataformError) WithUserAction(action string) *DataformError {
	e.UserAction = action
	return e
}

// WithSeverity sets the error severity
func (e *DataformError) WithSeverity(severity ErrorSeverity) *DataformError {
	e.Severity = severity
	return e
}

// AsRecoverable marks the error as recoverable
func (e *DataformError) AsRecoverable() *DataformError {
	e.Recoverable = true
	return e
}

// AsUnrecoverable marks the error as unrecoverable
func (e *DataformError) AsUnrecoverable() *DataformError {
	e.Recoverable = false
	return e
}

// Common error constructors for each category

// Configuration Errors
func ErrConfigNotFound(path string) *DataformError {
	return NewError(CategoryConfiguration, "config_not_found", "Configuration file not found").
		WithDetails(fmt.Sprintf("Path: %s", path)).
		WithUserAction("Run 'dataform-cli init' to create a new project or check the config path")
}

func ErrInvalidConfig(field string, value interface{}) *DataformError {
	return NewError(CategoryConfiguration, "invalid_config", "Invalid configuration value").
		WithDetails(fmt.Sprintf("Field: %s, Value: %v", field, value)).
		WithUserAction("Check your configuration file and fix the invalid value")
}

// Compilation Errors
func ErrSQLXParseError(file string, line int, msg string) *DataformError {
	return NewError(CategoryCompilation, "sqlx_parse_error", "SQLX parsing failed").
		WithDetails(fmt.Sprintf("File: %s, Line: %d, Error: %s", file, line, msg)).
		WithUserAction("Fix the SQLX syntax error in the specified file and line")
}

func ErrDependencyNotFound(file, dependency string) *DataformError {
	return NewError(CategoryCompilation, "dependency_not_found", "Dependency reference not found").
		WithDetails(fmt.Sprintf("File: %s, Dependency: %s", file, dependency)).
		WithUserAction("Check that the referenced file exists and is properly defined")
}

// Validation Errors
func ErrInvalidProject(reason string) *DataformError {
	return NewError(CategoryValidation, "invalid_project", "Project validation failed").
		WithDetails(reason).
		WithUserAction("Fix the project structure issues or run 'dataform-cli validate' for details")
}

func ErrCircularDependency(cycle []string) *DataformError {
	return NewError(CategoryValidation, "circular_dependency", "Circular dependency detected").
		WithDetails(fmt.Sprintf("Cycle: %v", cycle)).
		WithUserAction("Remove circular dependencies between the listed files")
}

// Runtime Errors
func ErrExecutionFailed(operation string, cause error) *DataformError {
	return NewError(CategoryRuntime, "execution_failed", "Operation execution failed").
		WithCause(cause).
		WithDetails(fmt.Sprintf("Operation: %s", operation)).
		WithUserAction("Check the error details and retry the operation")
}

// System Errors
func ErrFileNotFound(path string) *DataformError {
	return NewError(CategorySystem, "file_not_found", "File not found").
		WithDetails(fmt.Sprintf("Path: %s", path)).
		WithUserAction("Check that the file exists and you have read permissions")
}

func ErrPermissionDenied(path string) *DataformError {
	return NewError(CategorySystem, "permission_denied", "Permission denied").
		WithDetails(fmt.Sprintf("Path: %s", path)).
		WithUserAction("Check file permissions and ensure you have the required access")
}

// User Errors
func ErrInvalidInput(field, value string) *DataformError {
	return NewError(CategoryUser, "invalid_input", "Invalid input provided").
		WithDetails(fmt.Sprintf("Field: %s, Value: %s", field, value)).
		WithUserAction("Provide a valid value for the specified field")
}

// Network Errors
func ErrConnectionFailed(endpoint string, cause error) *DataformError {
	return NewError(CategoryNetwork, "connection_failed", "Network connection failed").
		WithCause(cause).
		WithDetails(fmt.Sprintf("Endpoint: %s", endpoint)).
		WithUserAction("Check your network connection and try again")
}

// Authentication Errors
func ErrAuthenticationFailed(details string) *DataformError {
	return NewError(CategoryAuthentication, "auth_failed", "Authentication failed").
		WithDetails(details).
		WithUserAction("Check your credentials and authentication configuration")
}

func ErrInsufficientPermissions(resource string) *DataformError {
	return NewError(CategoryAuthentication, "insufficient_permissions", "Insufficient permissions").
		WithDetails(fmt.Sprintf("Resource: %s", resource)).
		WithUserAction("Ensure you have the required permissions for this resource")
}