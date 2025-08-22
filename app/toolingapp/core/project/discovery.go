package project

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/jay/dataform-cli/foundation/logger"
	"github.com/jay/dataform-cli/foundation/errors"
)

// Discovery handles project discovery and location
type Discovery struct {
	log *logger.Logger
}

// ProjectInfo contains information about a discovered project
type ProjectInfo struct {
	RootPath     string
	Name         string
	IsDataform   bool
	HasConfig    bool
	ConfigPath   string
	Version      string
	Description  string
	Dependencies []string
}

// NewDiscovery creates a new project discovery service
func NewDiscovery(log *logger.Logger) *Discovery {
	return &Discovery{
		log: log,
	}
}

// FindProject discovers a Dataform project starting from the given directory
// It searches upward in the directory tree until it finds a dataform.json file
func (d *Discovery) FindProject(ctx context.Context, startDir string) (*ProjectInfo, error) {
	d.log.Info(ctx, "discovering project", "start_dir", startDir)

	// Convert to absolute path
	absPath, err := filepath.Abs(startDir)
	if err != nil {
		return nil, errors.ErrInvalidInput("directory", startDir).
			WithCause(err).
			WithUserAction("Provide a valid directory path")
	}

	// Search upward for dataform.json
	currentDir := absPath
	for {
		projectInfo, found, err := d.checkDirectory(ctx, currentDir)
		if err != nil {
			return nil, err
		}

		if found {
			d.log.Info(ctx, "project discovered", "root_path", projectInfo.RootPath, "name", projectInfo.Name)
			return projectInfo, nil
		}

		// Move up one directory
		parentDir := filepath.Dir(currentDir)
		
		// Stop if we've reached the root directory
		if parentDir == currentDir {
			break
		}
		
		currentDir = parentDir
	}

	return nil, errors.ErrInvalidProject("no dataform.json found in current directory or parent directories").
		WithUserAction("Navigate to a Dataform project directory or run 'dataform-cli init' to create a new project")
}

// CheckProject checks if a directory is a valid Dataform project
func (d *Discovery) CheckProject(ctx context.Context, projectDir string) (*ProjectInfo, error) {
	d.log.Info(ctx, "checking project", "project_dir", projectDir)

	projectInfo, found, err := d.checkDirectory(ctx, projectDir)
	if err != nil {
		return nil, err
	}

	if !found {
		return nil, errors.ErrInvalidProject("directory is not a Dataform project").
			WithDetails("dataform.json not found").
			WithUserAction("Run 'dataform-cli init' to initialize a new Dataform project")
	}

	return projectInfo, nil
}

// ListProjects finds all Dataform projects in a directory tree
func (d *Discovery) ListProjects(ctx context.Context, rootDir string, maxDepth int) ([]*ProjectInfo, error) {
	d.log.Info(ctx, "listing projects", "root_dir", rootDir, "max_depth", maxDepth)

	var projects []*ProjectInfo
	currentDepth := 0

	err := d.walkDirectories(ctx, rootDir, maxDepth, currentDepth, func(dir string) error {
		projectInfo, found, err := d.checkDirectory(ctx, dir)
		if err != nil {
			// Log error but continue searching
			d.log.Warn(ctx, "error checking directory", "dir", dir, "err", err)
			return nil
		}

		if found {
			projects = append(projects, projectInfo)
		}

		return nil
	})

	if err != nil {
		return nil, errors.NewError(errors.CategorySystem, "list_projects_failed", "failed to list projects").
			WithCause(err).
			WithUserAction("Check directory permissions and try again")
	}

	d.log.Info(ctx, "projects found", "count", len(projects))
	return projects, nil
}

// checkDirectory checks if a directory contains a Dataform project
func (d *Discovery) checkDirectory(ctx context.Context, dir string) (*ProjectInfo, bool, error) {
	dataformPath := filepath.Join(dir, "dataform.json")
	
	// Check if dataform.json exists
	if _, err := os.Stat(dataformPath); os.IsNotExist(err) {
		return nil, false, nil
	} else if err != nil {
		return nil, false, errors.ErrFileNotFound(dataformPath).WithCause(err)
	}

	// Read dataform.json to get project info
	projectInfo, err := d.parseDataformConfig(ctx, dataformPath)
	if err != nil {
		return nil, false, err
	}

	// Set basic project info
	projectInfo.RootPath = dir
	projectInfo.IsDataform = true
	projectInfo.HasConfig = true
	projectInfo.ConfigPath = dataformPath

	// Check for additional project files
	d.enrichProjectInfo(ctx, dir, projectInfo)

	return projectInfo, true, nil
}

// parseDataformConfig parses the dataform.json configuration
func (d *Discovery) parseDataformConfig(ctx context.Context, configPath string) (*ProjectInfo, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, errors.ErrFileNotFound(configPath).
			WithCause(err).
			WithUserAction("Check file permissions and ensure the file exists")
	}

	// For now, we'll do basic parsing. Later we can enhance this with full config parsing
	projectInfo := &ProjectInfo{
		Name:         filepath.Base(filepath.Dir(configPath)),
		Dependencies: []string{},
	}

	// Try to extract some basic info (this would be enhanced with proper JSON parsing)
	content := string(data)
	if strings.Contains(content, "\"warehouse\"") {
		if strings.Contains(content, "\"bigquery\"") {
			projectInfo.Description = "BigQuery Dataform project"
		}
	}

	return projectInfo, nil
}

// enrichProjectInfo adds additional information about the project
func (d *Discovery) enrichProjectInfo(ctx context.Context, projectDir string, info *ProjectInfo) {
	// Check for common directories
	requiredDirs := []string{"definitions"}
	optionalDirs := []string{"includes", "docs", "scripts"}

	for _, dir := range requiredDirs {
		dirPath := filepath.Join(projectDir, dir)
		if _, err := os.Stat(dirPath); err == nil {
			info.Dependencies = append(info.Dependencies, dir)
		}
	}

	for _, dir := range optionalDirs {
		dirPath := filepath.Join(projectDir, dir)
		if _, err := os.Stat(dirPath); err == nil {
			info.Dependencies = append(info.Dependencies, dir)
		}
	}

	// Check for workflow settings
	workflowPath := filepath.Join(projectDir, "workflow_settings.yaml")
	if _, err := os.Stat(workflowPath); err == nil {
		info.Dependencies = append(info.Dependencies, "workflow_settings.yaml")
	}

	// Check for CLI config
	cliConfigPath := filepath.Join(projectDir, ".dataform-cli.yaml")
	if _, err := os.Stat(cliConfigPath); err == nil {
		info.Dependencies = append(info.Dependencies, ".dataform-cli.yaml")
	}
}

// walkDirectories recursively walks directories up to maxDepth
func (d *Discovery) walkDirectories(ctx context.Context, dir string, maxDepth, currentDepth int, fn func(string) error) error {
	if currentDepth > maxDepth {
		return nil
	}

	// Process current directory
	if err := fn(dir); err != nil {
		return err
	}

	// Read subdirectories
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			subDir := filepath.Join(dir, entry.Name())
			if err := d.walkDirectories(ctx, subDir, maxDepth, currentDepth+1, fn); err != nil {
				return err
			}
		}
	}

	return nil
}

// GetProjectStatus returns the status of a project
func (d *Discovery) GetProjectStatus(ctx context.Context, projectInfo *ProjectInfo) (*ProjectStatus, error) {
	status := &ProjectStatus{
		Project:    projectInfo,
		Health:     "unknown",
		Issues:     []string{},
		Statistics: make(map[string]interface{}),
	}

	// Check project health
	if err := d.assessProjectHealth(ctx, projectInfo, status); err != nil {
		return nil, err
	}

	// Gather statistics
	if err := d.gatherProjectStatistics(ctx, projectInfo, status); err != nil {
		return nil, err
	}

	return status, nil
}

// ProjectStatus contains the status information of a project
type ProjectStatus struct {
	Project    *ProjectInfo
	Health     string // healthy, warning, error, unknown
	Issues     []string
	Statistics map[string]interface{}
}

// assessProjectHealth checks the overall health of the project
func (d *Discovery) assessProjectHealth(ctx context.Context, projectInfo *ProjectInfo, status *ProjectStatus) error {
	issueCount := 0

	// Check if required directories exist
	definitionsPath := filepath.Join(projectInfo.RootPath, "definitions")
	if _, err := os.Stat(definitionsPath); os.IsNotExist(err) {
		status.Issues = append(status.Issues, "Missing definitions directory")
		issueCount++
	}

	// Check if definitions directory has files
	if entries, err := os.ReadDir(definitionsPath); err == nil && len(entries) == 0 {
		status.Issues = append(status.Issues, "Empty definitions directory")
		issueCount++
	}

	// Determine overall health
	if issueCount == 0 {
		status.Health = "healthy"
	} else if issueCount < 3 {
		status.Health = "warning"
	} else {
		status.Health = "error"
	}

	return nil
}

// gatherProjectStatistics collects statistics about the project
func (d *Discovery) gatherProjectStatistics(ctx context.Context, projectInfo *ProjectInfo, status *ProjectStatus) error {
	stats := status.Statistics

	// Count files by type
	sqlxCount, sqlCount, jsCount, err := d.countFiles(projectInfo.RootPath)
	if err != nil {
		d.log.Warn(ctx, "failed to count files", "err", err)
	} else {
		stats["sqlx_files"] = sqlxCount
		stats["sql_files"] = sqlCount
		stats["js_files"] = jsCount
		stats["total_files"] = sqlxCount + sqlCount + jsCount
	}

	// Project size
	if size, err := d.calculateProjectSize(projectInfo.RootPath); err == nil {
		stats["size_bytes"] = size
	}

	return nil
}

// countFiles counts different types of files in the project
func (d *Discovery) countFiles(projectDir string) (sqlx, sql, js int, err error) {
	err = filepath.Walk(projectDir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return nil // Skip errors and continue
		}

		if !info.IsDir() {
			switch {
			case strings.HasSuffix(path, ".sqlx"):
				sqlx++
			case strings.HasSuffix(path, ".sql"):
				sql++
			case strings.HasSuffix(path, ".js"):
				js++
			}
		}

		return nil
	})

	return sqlx, sql, js, err
}

// calculateProjectSize calculates the total size of the project
func (d *Discovery) calculateProjectSize(projectDir string) (int64, error) {
	var size int64

	err := filepath.Walk(projectDir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return nil // Skip errors and continue
		}

		if !info.IsDir() {
			size += info.Size()
		}

		return nil
	})

	return size, err
}