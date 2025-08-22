package handlers

import (
	"context"
	"fmt"

	"github.com/jay/dataform-cli/foundation/logger"
	"github.com/jay/dataform-cli/app/toolingapp/core/project"
	"github.com/spf13/cobra"
)

func newInitCmd(ctx context.Context, log *logger.Logger) *cobra.Command {
	var (
		template        string
		bigqueryProject string
		location        string
		gitInit         bool
	)

	cmd := &cobra.Command{
		Use:   "init [project-name]",
		Short: "Initialize a new Dataform project",
		Long:  `Create a new Dataform project with the specified template and configuration.`,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectName := ""
			if len(args) > 0 {
				projectName = args[0]
			}

			initializer := project.NewInitializer(log)

			options := project.InitOptions{
				ProjectName:     projectName,
				Template:        template,
				BigQueryProject: bigqueryProject,
				Location:        location,
				GitInit:         gitInit,
				Directory:       projectDir,
			}

			if err := initializer.Initialize(ctx, options); err != nil {
				return fmt.Errorf("initializing project: %w", err)
			}

			log.Info(ctx, "project initialized successfully", "name", projectName, "template", template)
			return nil
		},
	}

	cmd.Flags().StringVar(&template, "template", "standard", "project template (minimal, standard, advanced)")
	cmd.Flags().StringVar(&bigqueryProject, "bigquery-project", "", "BigQuery project ID")
	cmd.Flags().StringVar(&location, "location", "US", "BigQuery location")
	cmd.Flags().BoolVar(&gitInit, "git", false, "initialize git repository")

	return cmd
}