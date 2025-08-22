package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jay/dataform-cli/foundation/logger"
)

// Manager handles all configuration operations
type Manager struct {
	log        *logger.Logger
	projectDir string
	profile    string
	verbose    bool
	dryRun     bool
	
	globalConfig  *GlobalConfig
	projectConfig *ProjectConfig
	profiles      *ProfileManager
}

// Options for creating a new configuration manager
type Options struct {
	ProjectDir string
	Profile    string
	Verbose    bool
	DryRun     bool
}

// NewManager creates a new configuration manager
func NewManager(opts Options) (*Manager, error) {
	log := logger.New(os.Stdout, logger.LevelInfo, "CONFIG", "develop")
	
	manager := &Manager{
		log:        log,
		projectDir: opts.ProjectDir,
		profile:    opts.Profile,
		verbose:    opts.Verbose,
		dryRun:     opts.DryRun,
	}

	if err := manager.load(); err != nil {
		return nil, fmt.Errorf("loading configuration: %w", err)
	}

	return manager, nil
}

// load loads all configuration files
func (m *Manager) load() error {
	// Load global configuration
	globalConfig, err := m.loadGlobalConfig()
	if err != nil {
		return fmt.Errorf("loading global config: %w", err)
	}
	m.globalConfig = globalConfig

	// Load project configuration if in a project directory
	if m.isProjectDirectory() {
		projectConfig, err := m.loadProjectConfig()
		if err != nil {
			return fmt.Errorf("loading project config: %w", err)
		}
		m.projectConfig = projectConfig
	}

	// Load profiles
	profiles, err := NewProfileManager(m.log)
	if err != nil {
		return fmt.Errorf("loading profiles: %w", err)
	}
	m.profiles = profiles

	return nil
}

// isProjectDirectory checks if the current directory contains a Dataform project
func (m *Manager) isProjectDirectory() bool {
	dataformJSON := filepath.Join(m.projectDir, "dataform.json")
	if _, err := os.Stat(dataformJSON); err == nil {
		return true
	}
	return false
}

// Get retrieves a configuration value
func (m *Manager) Get(key string) (interface{}, error) {
	// Implementation for getting config values
	// Priority: project config > profile config > global config
	return nil, fmt.Errorf("not implemented")
}

// Set updates a configuration value
func (m *Manager) Set(key string, value interface{}) error {
	// Implementation for setting config values
	return fmt.Errorf("not implemented")
}

// List returns all configuration values
func (m *Manager) List() (map[string]interface{}, error) {
	// Implementation for listing all config values
	return nil, fmt.Errorf("not implemented")
}

// Profile management methods
func (m *Manager) ListProfiles() ([]Profile, error) {
	return m.profiles.List()
}

func (m *Manager) CreateProfile(profile Profile) error {
	return m.profiles.Create(profile)
}

func (m *Manager) GetActiveProfile() (string, error) {
	if m.profile != "" {
		return m.profile, nil
	}
	return m.profiles.GetActive()
}

func (m *Manager) SetActiveProfile(name string) error {
	return m.profiles.SetActive(name)
}