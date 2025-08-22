package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// loadGlobalConfig loads the global CLI configuration
func (m *Manager) loadGlobalConfig() (*GlobalConfig, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("getting home directory: %w", err)
	}

	configPath := filepath.Join(home, ".dataform-cli", "config.yaml")

	// Create default config if it doesn't exist
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return m.createDefaultGlobalConfig(configPath)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("reading global config: %w", err)
	}

	var config GlobalConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing global config: %w", err)
	}

	return &config, nil
}

// loadProjectConfig loads project-specific configuration
func (m *Manager) loadProjectConfig() (*ProjectConfig, error) {
	config := &ProjectConfig{}

	// Load dataform.json
	dataformPath := filepath.Join(m.projectDir, "dataform.json")
	if _, err := os.Stat(dataformPath); err == nil {
		dataformConfig, err := m.loadDataformJSON(dataformPath)
		if err != nil {
			return nil, fmt.Errorf("loading dataform.json: %w", err)
		}
		config.DataformConfig = *dataformConfig
	}

	// Load workflow_settings.yaml
	workflowPath := filepath.Join(m.projectDir, "workflow_settings.yaml")
	if _, err := os.Stat(workflowPath); err == nil {
		workflowConfig, err := m.loadWorkflowSettings(workflowPath)
		if err != nil {
			return nil, fmt.Errorf("loading workflow_settings.yaml: %w", err)
		}
		config.WorkflowSettings = *workflowConfig
	}

	// Load tool-specific config
	toolConfigPath := filepath.Join(m.projectDir, ".dataform-cli.yaml")
	if _, err := os.Stat(toolConfigPath); err == nil {
		toolConfig, err := m.loadToolConfig(toolConfigPath)
		if err != nil {
			return nil, fmt.Errorf("loading tool config: %w", err)
		}
		config.ToolConfig = *toolConfig
	}

	return config, nil
}

// loadDataformJSON loads the dataform.json file
func (m *Manager) loadDataformJSON(path string) (*DataformJSON, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading dataform.json: %w", err)
	}

	var config DataformJSON
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing dataform.json: %w", err)
	}

	return &config, nil
}

// loadWorkflowSettings loads the workflow_settings.yaml file
func (m *Manager) loadWorkflowSettings(path string) (*WorkflowSettingsYAML, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading workflow_settings.yaml: %w", err)
	}

	var config WorkflowSettingsYAML
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing workflow_settings.yaml: %w", err)
	}

	return &config, nil
}

// loadToolConfig loads the tool-specific configuration
func (m *Manager) loadToolConfig(path string) (*ToolConfigYAML, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading tool config: %w", err)
	}

	var config ToolConfigYAML
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing tool config: %w", err)
	}

	return &config, nil
}

// createDefaultGlobalConfig creates a default global configuration
func (m *Manager) createDefaultGlobalConfig(path string) (*GlobalConfig, error) {
	config := &GlobalConfig{
		DefaultProfile: "default",
		Editor: EditorConfig{
			DefaultMode:  "auto",
			SyntaxCheck:  true,
			AutoComplete: true,
			WaitForExit:  true,
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "text",
		},
		Cache: CacheConfig{
			Enabled: true,
			TTL:     3600, // 1 hour
			MaxSize: 100 * 1024 * 1024, // 100MB
		},
		Updates: UpdateConfig{
			Enabled:   true,
			Frequency: 24 * 60 * 60, // 24 hours
		},
		Telemetry: TelemetryConfig{
			Enabled:   false,
			Anonymous: true,
			ErrorOnly: true,
		},
	}

	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("creating config directory: %w", err)
	}

	// Save default config
	data, err := yaml.Marshal(config)
	if err != nil {
		return nil, fmt.Errorf("marshaling default config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return nil, fmt.Errorf("writing default config: %w", err)
	}

	return config, nil
}