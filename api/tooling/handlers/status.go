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

func newStatusCmd(ctx context.Context, log *logger.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status [path]",
		Short: "Show project status and health information",
		Long: `Display comprehensive information about the Dataform project including:
- Project metadata and configuration
- File counts and statistics  
- Health status and issues
- Dependency information`,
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

			// Get project status
			projectStatus, err := discovery.GetProjectStatus(ctx, projectInfo)
			if err != nil {
				return fmt.Errorf("getting project status: %w", err)
			}

			// Display project information
			fmt.Printf("📋 Project Status Report\n")
			fmt.Printf("=======================\n\n")

			// Basic info
			fmt.Printf("🏷️  Name: %s\n", projectInfo.Name)
			fmt.Printf("📁 Root: %s\n", projectInfo.RootPath)
			fmt.Printf("⚙️  Config: %s\n", projectInfo.ConfigPath)
			if projectInfo.Description != "" {
				fmt.Printf("📝 Description: %s\n", projectInfo.Description)
			}

			// Health status
			healthIcon := "❓"
			switch projectStatus.Health {
			case "healthy":
				healthIcon = "✅"
			case "warning":
				healthIcon = "⚠️"
			case "error":
				healthIcon = "❌"
			}
			fmt.Printf("\n%s Health: %s\n", healthIcon, projectStatus.Health)

			// Issues
			if len(projectStatus.Issues) > 0 {
				fmt.Printf("\n🚨 Issues Found:\n")
				for _, issue := range projectStatus.Issues {
					fmt.Printf("  • %s\n", issue)
				}
			}

			// Statistics
			stats := projectStatus.Statistics
			if len(stats) > 0 {
				fmt.Printf("\n📊 Statistics:\n")

				if totalFiles, ok := stats["total_files"].(int); ok {
					fmt.Printf("  📄 Total Files: %d\n", totalFiles)
					
					if sqlx, ok := stats["sqlx_files"].(int); ok {
						fmt.Printf("    └─ SQLX files: %d\n", sqlx)
					}
					if sql, ok := stats["sql_files"].(int); ok {
						fmt.Printf("    └─ SQL files: %d\n", sql)
					}
					if js, ok := stats["js_files"].(int); ok {
						fmt.Printf("    └─ JavaScript files: %d\n", js)
					}
				}

				if size, ok := stats["size_bytes"].(int64); ok {
					sizeStr := formatBytes(size)
					fmt.Printf("  💾 Project Size: %s\n", sizeStr)
				}
			}

			// Dependencies/Components
			if len(projectInfo.Dependencies) > 0 {
				fmt.Printf("\n🔗 Components:\n")
				for _, dep := range projectInfo.Dependencies {
					fmt.Printf("  • %s\n", dep)
				}
			}

			// Configuration details
			fmt.Printf("\n⚙️  Configuration:\n")
			fmt.Printf("  • Dataform project: %v\n", projectInfo.IsDataform)
			fmt.Printf("  • Has config: %v\n", projectInfo.HasConfig)
			if projectInfo.Version != "" {
				fmt.Printf("  • Version: %s\n", projectInfo.Version)
			}

			return nil
		},
	}

	return cmd
}

// formatBytes converts bytes to human readable format
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}