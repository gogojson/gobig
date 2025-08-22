package handlers

import (
	"context"
	"errors"
	"fmt"

	"github.com/jay/dataform-cli/foundation/logger"
	dferrors "github.com/jay/dataform-cli/foundation/errors"
	"github.com/jay/dataform-cli/app/toolingapp/core/project"
	"github.com/spf13/cobra"
)

func newValidateCmd(ctx context.Context, log *logger.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validate [path]",
		Short: "Validate project structure and configuration",
		Long:  `Check the project structure, configuration files, and dependencies for validity.
		
If no path is provided, validates the current directory. The validator will search
upward to find a Dataform project (dataform.json file).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Determine project path
			targetPath := projectDir
			if len(args) > 0 {
				targetPath = args[0]
			}

			// Discover project
			discovery := project.NewDiscovery(log)
			projectInfo, err := discovery.FindProject(ctx, targetPath)
			if err != nil {
				var dfErr *dferrors.DataformError
				if errors.As(err, &dfErr) {
					fmt.Printf("❌ %s\n", dfErr.Message)
					if dfErr.UserAction != "" {
						fmt.Printf("💡 %s\n", dfErr.UserAction)
					}
					return nil // Don't return error to avoid double error display
				}
				return err
			}

			fmt.Printf("🔍 Validating project: %s\n", projectInfo.Name)
			fmt.Printf("📁 Project root: %s\n", projectInfo.RootPath)

			// Validate project
			validator := project.NewValidator(log)
			result, err := validator.Validate(ctx, projectInfo.RootPath)
			if err != nil {
				var dfErr *dferrors.DataformError
				if errors.As(err, &dfErr) {
					fmt.Printf("❌ Validation error: %s\n", dfErr.Message)
					if dfErr.UserAction != "" {
						fmt.Printf("💡 %s\n", dfErr.UserAction)
					}
					return nil
				}
				return fmt.Errorf("validation failed: %w", err)
			}

			// Display results
			if result.IsValid() {
				log.Info(ctx, "project validation passed")
				fmt.Println("✅ Project validation passed")
			} else {
				log.Error(ctx, "project validation failed", "errors", len(result.Errors))
				fmt.Printf("❌ Project validation failed (%d errors)\n", len(result.Errors))
				
				for _, validationErr := range result.Errors {
					fmt.Printf("  🔸 %s", validationErr.Message)
					if validationErr.File != "" {
						fmt.Printf(" (in %s)", validationErr.File)
					}
					fmt.Println()
					if validationErr.Suggestion != "" {
						fmt.Printf("    💡 %s\n", validationErr.Suggestion)
					}
				}
			}

			if len(result.Warnings) > 0 {
				fmt.Printf("⚠️  %d warnings:\n", len(result.Warnings))
				for _, warning := range result.Warnings {
					fmt.Printf("  🔸 %s", warning.Message)
					if warning.File != "" {
						fmt.Printf(" (in %s)", warning.File)
					}
					fmt.Println()
				}
			}

			// Show project status
			if projectStatus, err := discovery.GetProjectStatus(ctx, projectInfo); err == nil {
				fmt.Printf("\n📊 Project Status: %s\n", projectStatus.Health)
				if stats := projectStatus.Statistics; len(stats) > 0 {
					if totalFiles, ok := stats["total_files"].(int); ok && totalFiles > 0 {
						fmt.Printf("📄 Files: %d total", totalFiles)
						if sqlx, ok := stats["sqlx_files"].(int); ok {
							fmt.Printf(" (%d SQLX", sqlx)
						}
						if sql, ok := stats["sql_files"].(int); ok {
							fmt.Printf(", %d SQL", sql)
						}
						if js, ok := stats["js_files"].(int); ok {
							fmt.Printf(", %d JS", js)
						}
						fmt.Println(")")
					}
				}
			}

			return nil
		},
	}

	return cmd
}