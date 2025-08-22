package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jay/dataform-cli/foundation/logger"
	"gopkg.in/yaml.v3"
)

// ProfileManager manages BigQuery connection profiles
type ProfileManager struct {
	log          *logger.Logger
	profilesPath string
	profiles     map[string]Profile
	active       string
}

// NewProfileManager creates a new profile manager
func NewProfileManager(log *logger.Logger) (*ProfileManager, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("getting home directory: %w", err)
	}

	profilesPath := filepath.Join(home, ".dataform-cli", "profiles.yaml")

	pm := &ProfileManager{
		log:          log,
		profilesPath: profilesPath,
		profiles:     make(map[string]Profile),
	}

	if err := pm.load(); err != nil {
		return nil, fmt.Errorf("loading profiles: %w", err)
	}

	return pm, nil
}

// load loads profiles from the profiles file
func (pm *ProfileManager) load() error {
	if _, err := os.Stat(pm.profilesPath); os.IsNotExist(err) {
		// Create default profiles file
		return pm.createDefaults()
	}

	data, err := os.ReadFile(pm.profilesPath)
	if err != nil {
		return fmt.Errorf("reading profiles file: %w", err)
	}

	var config struct {
		Active   string             `yaml:"active"`
		Profiles map[string]Profile `yaml:"profiles"`
	}

	if err := yaml.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("parsing profiles file: %w", err)
	}

	pm.active = config.Active
	pm.profiles = config.Profiles

	return nil
}

// save saves profiles to the profiles file
func (pm *ProfileManager) save() error {
	// Ensure directory exists
	dir := filepath.Dir(pm.profilesPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating profiles directory: %w", err)
	}

	config := struct {
		Active   string             `yaml:"active"`
		Profiles map[string]Profile `yaml:"profiles"`
	}{
		Active:   pm.active,
		Profiles: pm.profiles,
	}

	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("marshaling profiles: %w", err)
	}

	if err := os.WriteFile(pm.profilesPath, data, 0644); err != nil {
		return fmt.Errorf("writing profiles file: %w", err)
	}

	return nil
}

// createDefaults creates a default profiles configuration
func (pm *ProfileManager) createDefaults() error {
	defaultProfile := Profile{
		Name:        "default",
		Description: "Default BigQuery profile",
		Location:    "US",
		Credentials: CredentialConfig{
			Type: "default",
		},
	}

	pm.profiles["default"] = defaultProfile
	pm.active = "default"

	return pm.save()
}

// List returns all available profiles
func (pm *ProfileManager) List() ([]Profile, error) {
	profiles := make([]Profile, 0, len(pm.profiles))
	for _, profile := range pm.profiles {
		profiles = append(profiles, profile)
	}
	return profiles, nil
}

// Create creates a new profile
func (pm *ProfileManager) Create(profile Profile) error {
	if _, exists := pm.profiles[profile.Name]; exists {
		return fmt.Errorf("profile '%s' already exists", profile.Name)
	}

	pm.profiles[profile.Name] = profile
	return pm.save()
}

// Get retrieves a profile by name
func (pm *ProfileManager) Get(name string) (Profile, error) {
	profile, exists := pm.profiles[name]
	if !exists {
		return Profile{}, fmt.Errorf("profile '%s' not found", name)
	}
	return profile, nil
}

// GetActive returns the name of the active profile
func (pm *ProfileManager) GetActive() (string, error) {
	if pm.active == "" {
		return "default", nil
	}
	return pm.active, nil
}

// SetActive sets the active profile
func (pm *ProfileManager) SetActive(name string) error {
	if _, exists := pm.profiles[name]; !exists {
		return fmt.Errorf("profile '%s' not found", name)
	}

	pm.active = name
	return pm.save()
}

// Delete removes a profile
func (pm *ProfileManager) Delete(name string) error {
	if name == "default" {
		return fmt.Errorf("cannot delete default profile")
	}

	if _, exists := pm.profiles[name]; !exists {
		return fmt.Errorf("profile '%s' not found", name)
	}

	delete(pm.profiles, name)

	// If we deleted the active profile, switch to default
	if pm.active == name {
		pm.active = "default"
	}

	return pm.save()
}