package main

import (
	"adkInGolangPoc/agents"
	"context"
	"log"
	"os"

	"google.golang.org/adk/cmd/launcher/full"
)

func main() {
	ctx := context.Background()

	model, err := agents.LLM(ctx, os.Getenv("GEMINI_API_KEY"))
	config, err := agents.LauncherConfig(model)

	launch := full.NewLauncher()
	if err = launch.Execute(ctx, config, os.Args[1:]); err != nil {
		log.Fatalf("[MAIN] Run failed: %v\n\n%s", err, launch.CommandLineSyntax())
	}
}
