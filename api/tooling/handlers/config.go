package handlers

import (
	"context"
	"fmt"

	"github.com/jay/dataform-cli/foundation/logger"
	"github.com/jay/dataform-cli/app/toolingapp/config"
	"github.com/spf13/cobra"
)

func newConfigCmd(ctx context.Context, log *logger.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage configuration settings",
		Long:  `Get, set, and list configuration values for the CLI tool.`,
	}

	cmd.AddCommand(
		newConfigGetCmd(ctx, log),
		newConfigSetCmd(ctx, log),
		newConfigListCmd(ctx, log),
	)

	return cmd
}

func newConfigGetCmd(ctx context.Context, log *logger.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <key>",
		Short: "Get a configuration value",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			configManager, err := getConfigManager(cmd.Context())
			if err != nil {
				return err
			}

			key := args[0]
			value, err := configManager.Get(key)
			if err != nil {
				return fmt.Errorf("getting config value: %w", err)
			}

			fmt.Printf("%s = %v\n", key, value)
			return nil
		},
	}

	return cmd
}

func newConfigSetCmd(ctx context.Context, log *logger.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Set a configuration value",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			configManager, err := getConfigManager(cmd.Context())
			if err != nil {
				return err
			}

			key, value := args[0], args[1]
			if err := configManager.Set(key, value); err != nil {
				return fmt.Errorf("setting config value: %w", err)
			}

			log.Info(ctx, "configuration updated", "key", key)
			fmt.Printf("Set %s = %s\n", key, value)
			return nil
		},
	}

	return cmd
}

func newConfigListCmd(ctx context.Context, log *logger.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all configuration values",
		RunE: func(cmd *cobra.Command, args []string) error {
			configManager, err := getConfigManager(cmd.Context())
			if err != nil {
				return err
			}

			configs, err := configManager.List()
			if err != nil {
				return fmt.Errorf("listing config values: %w", err)
			}

			fmt.Println("Configuration:")
			for key, value := range configs {
				fmt.Printf("  %s = %v\n", key, value)
			}

			return nil
		},
	}

	return cmd
}

func getConfigManager(ctx context.Context) (*config.Manager, error) {
	configManager, ok := ctx.Value("config").(*config.Manager)
	if !ok {
		return nil, fmt.Errorf("config manager not found in context")
	}
	return configManager, nil
}