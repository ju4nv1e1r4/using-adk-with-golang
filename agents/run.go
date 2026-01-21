package agents

import (
	"fmt"
	"iter"
	"log"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/cmd/launcher"
	"google.golang.org/adk/model"
	"google.golang.org/adk/session"
	"google.golang.org/genai"
)

func (a Agent) Run(ctx agent.InvocationContext) iter.Seq2[*session.Event, error] {
	return func(yield func(*session.Event, error) bool) {
		yield(&session.Event{
			LLMResponse: model.LLMResponse{
				Content: &genai.Content{
					Parts: []*genai.Part{
						{
							Text: fmt.Sprintf("Hello from my agent id: %v!\n", a.id),
						},
					},
				},
			},
		}, nil)
	}
}

func LauncherConfig(model model.LLM) (*launcher.Config, error) {
	sequentialAgent, err := Process(model)
	if err != nil {
		log.Fatalf("[LAUNCHER_CONFIGURATION] Failed to create sequential agent: %v", err)
	}

	config := &launcher.Config{
		// NOTE: optionally we can use `AgentLoader: agent.MultiLoader(),` to use multi agents besides a root single agent
		AgentLoader: agent.NewSingleLoader(sequentialAgent),
		SessionService: session.InMemoryService(),
	}

	return config, nil
}
