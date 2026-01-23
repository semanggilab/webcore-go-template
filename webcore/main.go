package main

import (
	"context"
	"log"

	"github.com/semanggilab/webcorego-template-app/deps"
	"github.com/webcore-go/webcore/app/core"
	"github.com/webcore-go/webcore/app/out"
	"github.com/webcore-go/webcore/infra/config"
)

func main() {
	ctx := context.Background()

	// Load configuration
	cfg := config.Config{}
	if err := config.LoadDefaultConfig(&cfg); err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	out.SetEnvironment(cfg.App.Environment)

	// Initialize application
	application := core.NewApp(ctx, &cfg, deps.APP_LIBRARIES, deps.APP_PACKAGES)

	// Start the application
	if err := application.Start(); err != nil {
		log.Fatalf("Failed to start application: %v", err)
	}
}
