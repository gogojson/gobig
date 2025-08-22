package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jay/dataform-cli/api/tooling/handlers"
	"github.com/jay/dataform-cli/foundation/logger"
)

var build = "develop"

func main() {
	log := logger.New(os.Stdout, logger.LevelInfo, "DATAFORM-CLI", build)

	ctx := context.Background()

	if err := handlers.Execute(ctx, build, log); err != nil {
		log.Error(ctx, "startup", "err", err)
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}