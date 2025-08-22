package handlers

import (
	"context"
	"fmt"
	"strings"

	"github.com/jay/dataform-cli/foundation/logger"
	"github.com/jay/dataform-cli/app/toolingapp/core/compiler"
	"github.com/spf13/cobra"
)

func newCompileCmd(ctx context.Context, log *logger.Logger) *cobra.Command {
	var (
		filePattern string
		outputDir   string
		watch       bool
		showDiff    bool
	)

	cmd := &cobra.Command{
		Use:   "compile [file-pattern]",
		Short: "Compile SQLX files to SQL",
		Long:  `Compile SQLX template files to standard SQL using JavaScript templating.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				filePattern = args[0]
			}

			dataformCompiler := compiler.NewDataformCompiler(log, compiler.Config{
				ProjectDir: projectDir,
				OutputDir:  outputDir,
			})

			if watch {
				log.Info(ctx, "starting watch mode")
				return dataformCompiler.Watch(ctx, filePattern)
			}

			result, err := dataformCompiler.Compile(ctx, filePattern)
			if err != nil {
				return fmt.Errorf("compilation failed: %w", err)
			}

			log.Info(ctx, "compilation completed", 
				"files_compiled", len(result.CompiledFiles),
				"errors", len(result.Errors),
				"warnings", len(result.Warnings))

			if len(result.Errors) > 0 {
				fmt.Printf("❌ Compilation failed with %d errors:\n", len(result.Errors))
				for _, err := range result.Errors {
					fmt.Printf("  %s:%d:%d - %s\n", err.File, err.Line, err.Column, err.Message)
				}
				return fmt.Errorf("compilation errors occurred")
			}

			if len(result.Warnings) > 0 {
				fmt.Printf("⚠️  %d warnings:\n", len(result.Warnings))
				for _, warning := range result.Warnings {
					fmt.Printf("  %s:%d:%d - %s\n", warning.File, warning.Line, warning.Column, warning.Message)
				}
			}

			fmt.Printf("✅ Successfully compiled %d files\n", len(result.CompiledFiles))

			if showDiff {
				for _, file := range result.CompiledFiles {
					if file.HasChanges {
						fmt.Printf("\n📄 Changes in %s:\n", file.Path)
						fmt.Println(strings.Join(file.DiffLines, "\n"))
					}
				}
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&outputDir, "output", "", "output directory for compiled SQL")
	cmd.Flags().BoolVar(&watch, "watch", false, "watch for file changes and auto-compile")
	cmd.Flags().BoolVar(&showDiff, "diff", false, "show compilation differences")

	return cmd
}