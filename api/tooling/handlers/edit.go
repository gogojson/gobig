package handlers

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/jay/dataform-cli/foundation/logger"
	"github.com/jay/dataform-cli/app/toolingapp/core/editor"
	"github.com/spf13/cobra"
)

func newEditCmd(ctx context.Context, log *logger.Logger) *cobra.Command {
	var (
		editorMode   string
		syntaxCheck  bool
		autoComplete bool
		liveCompile  bool
	)

	cmd := &cobra.Command{
		Use:   "edit <file-path>",
		Short: "Edit Dataform files with integrated editor",
		Long:  `Open and edit SQLX, SQL, or JavaScript files with syntax highlighting and validation.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			filePath := args[0]
			if !filepath.IsAbs(filePath) {
				filePath = filepath.Join(projectDir, filePath)
			}

			editorSystem := editor.NewSystem(log)

			options := editor.EditOptions{
				Mode:         editor.ParseMode(editorMode),
				SyntaxCheck:  syntaxCheck,
				AutoComplete: autoComplete,
				LiveCompile:  liveCompile,
			}

			if err := editorSystem.EditFile(ctx, filePath, options); err != nil {
				return fmt.Errorf("editing file: %w", err)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&editorMode, "mode", "auto", "editor mode (external, builtin, auto)")
	cmd.Flags().BoolVar(&syntaxCheck, "syntax-check", true, "enable syntax validation")
	cmd.Flags().BoolVar(&autoComplete, "auto-complete", true, "enable auto-completion")
	cmd.Flags().BoolVar(&liveCompile, "live-compile", false, "compile SQLX on save")

	return cmd
}