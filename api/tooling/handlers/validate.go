package handlers

import (
	"context"
	"fmt"

	"github.com/jay/dataform-cli/foundation/logger"
	"github.com/jay/dataform-cli/app/toolingapp/core/project"
	"github.com/spf13/cobra"
)

func newValidateCmd(ctx context.Context, log *logger.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate project structure and configuration",
		Long:  `Check the project structure, configuration files, and dependencies for validity.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			validator := project.NewValidator(log)

			result, err := validator.Validate(ctx, projectDir)
			if err != nil {
				return fmt.Errorf("validation failed: %w", err)
			}

			if result.IsValid() {
				log.Info(ctx, "project validation passed")
				fmt.Println("✅ Project validation passed")
			} else {
				log.Error(ctx, "project validation failed", "errors", len(result.Errors))
				fmt.Printf("❌ Project validation failed (%d errors)\n", len(result.Errors))
				
				for _, err := range result.Errors {
					fmt.Printf("  - %s\n", err.Message)
				}
			}

			if len(result.Warnings) > 0 {
				fmt.Printf("⚠️  %d warnings:\n", len(result.Warnings))
				for _, warning := range result.Warnings {
					fmt.Printf("  - %s\n", warning.Message)
				}
			}

			return nil
		},
	}

	return cmd
}