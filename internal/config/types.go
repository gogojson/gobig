package config

import "time"

// GlobalConfig represents the global CLI configuration
type GlobalConfig struct {
	DefaultProfile string        `yaml:"defaultProfile"`
	Editor         EditorConfig  `yaml:"editor"`
	Logging        LoggingConfig `yaml:"logging"`
	Cache          CacheConfig   `yaml:"cache"`
	Updates        UpdateConfig  `yaml:"updates"`
	Telemetry      TelemetryConfig `yaml:"telemetry"`
}

// ProjectConfig represents project-specific configuration
type ProjectConfig struct {
	DataformConfig   DataformJSON         `yaml:"dataform"`
	WorkflowSettings WorkflowSettingsYAML `yaml:"workflow"`
	ToolConfig       ToolConfigYAML       `yaml:"tool"`
}

// DataformJSON represents the dataform.json configuration
type DataformJSON struct {
	Warehouse       string                 `json:"warehouse"`
	DefaultSchema   string                 `json:"defaultSchema"`
	DefaultDatabase string                 `json:"defaultDatabase"`
	AssertionSchema string                 `json:"assertionSchema"`
	DefaultLocation string                 `json:"defaultLocation"`
	Vars            map[string]interface{} `json:"vars"`
	Dependencies    []string               `json:"dependencies"`
}

// WorkflowSettingsYAML represents workflow_settings.yaml
type WorkflowSettingsYAML struct {
	DefaultProject  string            `yaml:"defaultProject"`
	DefaultLocation string            `yaml:"defaultLocation"`
	DefaultDataset  string            `yaml:"defaultDataset"`
	TimeZone        string            `yaml:"timeZone"`
	Tags            []string          `yaml:"tags"`
	Vars            map[string]string `yaml:"vars"`
}

// ToolConfigYAML represents the tool-specific configuration
type ToolConfigYAML struct {
	Editor    EditorConfig    `yaml:"editor"`
	Execution ExecutionConfig `yaml:"execution"`
	BigQuery  BigQueryConfig  `yaml:"bigquery"`
}

// EditorConfig configures the editor behavior
type EditorConfig struct {
	Command      string   `yaml:"command"`
	Args         []string `yaml:"args"`
	WaitForExit  bool     `yaml:"waitForExit"`
	SyntaxCheck  bool     `yaml:"syntaxCheck"`
	AutoComplete bool     `yaml:"autoComplete"`
	DefaultMode  string   `yaml:"defaultMode"`
}

// ExecutionConfig configures execution behavior
type ExecutionConfig struct {
	DefaultConcurrency int    `yaml:"defaultConcurrency"`
	TimeoutSeconds     int    `yaml:"timeoutSeconds"`
	RetryAttempts      int    `yaml:"retryAttempts"`
	DryRunDefault      bool   `yaml:"dryRunDefault"`
	ProgressDisplay    string `yaml:"progressDisplay"`
}

// BigQueryConfig configures BigQuery connection
type BigQueryConfig struct {
	Project     string `yaml:"project"`
	Location    string `yaml:"location"`
	Dataset     string `yaml:"dataset"`
	MaxRetries  int    `yaml:"maxRetries"`
	Timeout     int    `yaml:"timeout"`
}

// LoggingConfig configures logging behavior
type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
	File   string `yaml:"file"`
}

// CacheConfig configures caching behavior
type CacheConfig struct {
	Enabled bool          `yaml:"enabled"`
	TTL     time.Duration `yaml:"ttl"`
	MaxSize int64         `yaml:"maxSize"`
	Dir     string        `yaml:"dir"`
}

// UpdateConfig configures update checking
type UpdateConfig struct {
	Enabled   bool          `yaml:"enabled"`
	Frequency time.Duration `yaml:"frequency"`
}

// TelemetryConfig configures telemetry collection
type TelemetryConfig struct {
	Enabled    bool `yaml:"enabled"`
	Anonymous  bool `yaml:"anonymous"`
	ErrorOnly  bool `yaml:"errorOnly"`
}

// Profile represents a BigQuery connection profile
type Profile struct {
	Name            string           `yaml:"name"`
	Description     string           `yaml:"description"`
	BigQueryProject string           `yaml:"bigqueryProject"`
	Location        string           `yaml:"location"`
	DefaultDataset  string           `yaml:"defaultDataset"`
	Credentials     CredentialConfig `yaml:"credentials"`
	Vars            map[string]string `yaml:"vars"`
	Inherits        string           `yaml:"inherits"`
}

// CredentialConfig configures authentication
type CredentialConfig struct {
	Type            string   `yaml:"type"`
	KeyPath         string   `yaml:"keyPath"`
	Scopes          []string `yaml:"scopes"`
	ImpersonateUser string   `yaml:"impersonateUser"`
}