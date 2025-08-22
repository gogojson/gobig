package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/jay/dataform-cli/foundation/logger"
	"github.com/jay/dataform-cli/app/toolingapp/core/executor"
	"github.com/spf13/cobra"
)

func newRunCmd(ctx context.Context, log *logger.Logger) *cobra.Command {
	var (
		tags        []string
		files       []string
		concurrency int
		timeout     time.Duration
		incremental bool
	)

	cmd := &cobra.Command{
		Use:   "run [targets...]",
		Short: "Execute Dataform transformations in BigQuery",
		Long:  `Compile and execute Dataform transformations, tables, views, and assertions in BigQuery.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			engine := executor.NewExecutionEngine(log, executor.Config{
				ProjectDir: projectDir,
			})

			executionCtx := executor.ExecutionContext{
				DryRun:      dryRun,
				Tags:        tags,
				Files:       files,
				Targets:     args,
				Concurrency: concurrency,
				Timeout:     timeout,
				Incremental: incremental,
			}

			if dryRun {
				log.Info(ctx, "running in dry-run mode")
			}

			// Plan execution
			plan, err := engine.Plan(ctx, executionCtx)
			if err != nil {
				return fmt.Errorf("execution planning failed: %w", err)
			}

			log.Info(ctx, "execution plan created",
				"total_actions", plan.TotalActions,
				"phases", len(plan.Phases),
				"estimated_time", plan.EstimatedTime)

			if verbose {
				fmt.Printf("📋 Execution Plan:\n")
				fmt.Printf("  Total Actions: %d\n", plan.TotalActions)
				fmt.Printf("  Execution Phases: %d\n", len(plan.Phases))
				fmt.Printf("  Estimated Time: %s\n", plan.EstimatedTime)
				
				for i, phase := range plan.Phases {
					fmt.Printf("  Phase %d: %d actions\n", i+1, len(phase.Actions))
					if verbose && len(phase.Actions) <= 10 {
						for _, action := range phase.Actions {
							fmt.Printf("    - %s (%s)\n", action.Name, action.Type)
						}
					}
				}
			}

			// Execute plan
			result, err := engine.Execute(ctx, plan)
			if err != nil {
				return fmt.Errorf("execution failed: %w", err)
			}

			log.Info(ctx, "execution completed",
				"completed", len(result.CompletedActions),
				"failed", len(result.FailedActions),
				"duration", result.Duration)

			if len(result.FailedActions) > 0 {
				fmt.Printf("❌ Execution failed (%d/%d actions failed):\n", 
					len(result.FailedActions), plan.TotalActions)
				for _, action := range result.FailedActions {
					fmt.Printf("  - %s: %s\n", action.Name, action.Error)
				}
				return fmt.Errorf("execution had failures")
			}

			fmt.Printf("✅ Successfully executed %d actions in %s\n", 
				len(result.CompletedActions), result.Duration)

			if len(result.Warnings) > 0 {
				fmt.Printf("⚠️  %d warnings:\n", len(result.Warnings))
				for _, warning := range result.Warnings {
					fmt.Printf("  - %s\n", warning)
				}
			}

			return nil
		},
	}

	cmd.Flags().StringSliceVar(&tags, "tags", nil, "filter by tags")
	cmd.Flags().StringSliceVar(&files, "files", nil, "specific files to execute")
	cmd.Flags().IntVar(&concurrency, "concurrency", 5, "number of parallel executions")
	cmd.Flags().DurationVar(&timeout, "timeout", 30*time.Minute, "execution timeout")
	cmd.Flags().BoolVar(&incremental, "incremental", false, "run only changed files and dependencies")

	return cmd
}