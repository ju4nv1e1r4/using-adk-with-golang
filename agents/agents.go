package agents

import (
	"log"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/agent/workflowagents/sequentialagent"
	"google.golang.org/adk/model"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/geminitool"
)

func Agents(model model.LLM) (agent.Agent, agent.Agent, agent.Agent, error) {
	planner, err := llmagent.New(llmagent.Config{
		Name:        "Planner",
		Model:       model,
		Instruction: "You are a planner agent. You must plan before general tasks.",
		Tools: []tool.Tool{
			geminitool.GoogleSearch{},
		},
	})
	if err != nil {
		log.Fatalf("[AGENTS] Failed to create agent: %v", err)
	}

	reasoner, err := llmagent.New(llmagent.Config{
		Name:        "Reasoner",
		Model:       model,
		Instruction: "You are a reasoner agent. You must reason before general tasks.",
	})
	if err != nil {
		log.Fatalf("[AGENTS] Failed to create agent: %v", err)
	}

	executor, err := llmagent.New(llmagent.Config{
		Name:        "Executor",
		Model:       model,
		Instruction: "You are an executor agent. You must execute general tasks.",
	})
	if err != nil {
		log.Fatalf("[AGENTS] Failed to create agent: %v", err)
	}

	return planner, reasoner, executor, nil
}

func Process(model model.LLM) (agent.Agent, error) {
	planner, reasoner, executor, err := Agents(model)
	if err != nil {
		log.Fatalf("[PROCESS] Failed to create agents: %v", err)
	}

	seqAgent, nil := sequentialagent.New(sequentialagent.Config{
		AgentConfig: agent.Config{
			Name:        "sequential_agent",
			Description: "A sequential agent that run tasks from sub-agents.",
			SubAgents: []agent.Agent{
				planner,
				reasoner,
				executor,
			},
		},
	})
	if err != nil {
		log.Fatalf("[PROCESS] Failed to create sequential agent: %v", err)
	}

	return seqAgent, nil
}
