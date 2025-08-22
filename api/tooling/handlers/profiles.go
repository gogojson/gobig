package handlers

import (
	"context"
	"fmt"

	"github.com/jay/dataform-cli/foundation/logger"
	"github.com/jay/dataform-cli/app/toolingapp/config"
	"github.com/spf13/cobra"
)

func newProfilesCmd(ctx context.Context, log *logger.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "profiles",
		Short: "Manage BigQuery profiles",
		Long:  `Create, list, and switch between BigQuery connection profiles.`,
	}

	cmd.AddCommand(
		newProfilesListCmd(ctx, log),
		newProfilesCreateCmd(ctx, log),
		newProfilesSwitchCmd(ctx, log),
	)

	return cmd
}

func newProfilesListCmd(ctx context.Context, log *logger.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List available profiles",
		RunE: func(cmd *cobra.Command, args []string) error {
			configManager, err := getConfigManager(cmd.Context())
			if err != nil {
				return err
			}

			profiles, err := configManager.ListProfiles()
			if err != nil {
				return fmt.Errorf("listing profiles: %w", err)
			}

			activeProfile, _ := configManager.GetActiveProfile()

			fmt.Println("Available profiles:")
			for _, profile := range profiles {
				marker := " "
				if profile.Name == activeProfile {
					marker = "*"
				}
				fmt.Printf("%s %s - %s (Project: %s)\n", 
					marker, profile.Name, profile.Description, profile.BigQueryProject)
			}

			return nil
		},
	}

	return cmd
}

func newProfilesCreateCmd(ctx context.Context, log *logger.Logger) *cobra.Command {
	var (
		description     string
		bigqueryProject string
		location        string
		dataset         string
		credentialsType string
		keyPath         string
	)

	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "Create a new profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			configManager, err := getConfigManager(cmd.Context())
			if err != nil {
				return err
			}

			profileName := args[0]
			
			profile := config.Profile{
				Name:            profileName,
				Description:     description,
				BigQueryProject: bigqueryProject,
				Location:        location,
				DefaultDataset:  dataset,
				Credentials: config.CredentialConfig{
					Type:    credentialsType,
					KeyPath: keyPath,
				},
			}

			if err := configManager.CreateProfile(profile); err != nil {
				return fmt.Errorf("creating profile: %w", err)
			}

			log.Info(ctx, "profile created", "name", profileName)
			fmt.Printf("✅ Profile '%s' created successfully\n", profileName)
			return nil
		},
	}

	cmd.Flags().StringVar(&description, "description", "", "profile description")
	cmd.Flags().StringVar(&bigqueryProject, "bigquery-project", "", "BigQuery project ID")
	cmd.Flags().StringVar(&location, "location", "US", "BigQuery location")
	cmd.Flags().StringVar(&dataset, "dataset", "", "default dataset")
	cmd.Flags().StringVar(&credentialsType, "creds-type", "default", "credentials type (service_account, user, default)")
	cmd.Flags().StringVar(&keyPath, "key-path", "", "path to service account key file")

	cmd.MarkFlagRequired("bigquery-project")

	return cmd
}

func newProfilesSwitchCmd(ctx context.Context, log *logger.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "switch <name>",
		Short: "Switch to a different profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			configManager, err := getConfigManager(cmd.Context())
			if err != nil {
				return err
			}

			profileName := args[0]

			if err := configManager.SetActiveProfile(profileName); err != nil {
				return fmt.Errorf("switching profile: %w", err)
			}

			log.Info(ctx, "profile switched", "name", profileName)
			fmt.Printf("✅ Switched to profile '%s'\n", profileName)
			return nil
		},
	}

	return cmd
}