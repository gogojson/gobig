package handlers

import (
	"context"
	"fmt"
	"os"

	"github.com/jay/dataform-cli/foundation/logger"
	"github.com/jay/dataform-cli/app/toolingapp/config"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile    string
	projectDir string
	profile    string
	verbose    bool
	dryRun     bool
)

// Execute runs the root command
func Execute(ctx context.Context, build string, log *logger.Logger) error {
	rootCmd := newRootCmd(ctx, build, log)
	return rootCmd.Execute()
}

func newRootCmd(ctx context.Context, build string, log *logger.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dataform-cli",
		Short: "A powerful CLI tool for editing and executing BigQuery Dataform files",
		Long: `DataForm CLI is a comprehensive command-line tool for managing BigQuery Dataform projects.
It provides editing capabilities, compilation, execution, and project management features.`,
		Version: build,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return initConfig(ctx, log)
		},
	}

	// Global flags
	cmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.dataform-cli.yaml)")
	cmd.PersistentFlags().StringVarP(&projectDir, "project-dir", "p", ".", "project directory")
	cmd.PersistentFlags().StringVar(&profile, "profile", "", "profile to use")
	cmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
	cmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "show what would be done without executing")

	// Add subcommands
	cmd.AddCommand(
		newInitCmd(ctx, log),
		newValidateCmd(ctx, log),
		newStatusCmd(ctx, log),
		newEditCmd(ctx, log),
		newCompileCmd(ctx, log),
		newRunCmd(ctx, log),
		newConfigCmd(ctx, log),
		newProfilesCmd(ctx, log),
	)

	return cmd
}

func initConfig(ctx context.Context, log *logger.Logger) error {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("getting home directory: %w", err)
		}

		viper.AddConfigPath(home)
		viper.AddConfigPath(".")
		viper.SetConfigType("yaml")
		viper.SetConfigName(".dataform-cli")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		if verbose {
			log.Info(ctx, "config", "file", viper.ConfigFileUsed())
		}
	}

	// Initialize configuration manager
	configManager, err := config.NewManager(config.Options{
		ProjectDir: projectDir,
		Profile:    profile,
		Verbose:    verbose,
		DryRun:     dryRun,
	})
	if err != nil {
		return fmt.Errorf("initializing config manager: %w", err)
	}

	// Store config manager in context for subcommands
	// Note: In a real implementation, we'd use a proper context key type
	_ = configManager // Use the config manager or store it appropriately

	return nil
}