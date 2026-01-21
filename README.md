# ADK in Golang PoC

Yo! Welcome to my playground. This is a Proof of Concept (PoC) messing around with the **Google Agent Development Kit (ADK)** in Go.

Basically, I wanted to see if I could get a bunch of AI agents to talk to each other in a line without setting my computer on fire. Spoiler: It works. Of course it works! HAHA
This is one of the best SDKs for AI Agents. Enjoy it!

## What's under the hood?

The core logic lives in `agents/agents.go`. I set up a **Sequential Workflow** (think of it like a bucket brigade) with three specific agents:

1.  **Planner**: The "idea guy". It plans out tasks and actually has access to **Google Search** to look stuff up.
2.  **Reasoner**: The philosopher. It takes the plan and thinks about it deeply.
3.  **Executor**: The closer. It takes the reasoned plan and executes the tasks.

## How to Run It

First off, you need a Gemini API key. If you don't have one, go grab it from AI Studio.

1.  **Export your key**:
    ```bash
    export GEMINI_API_KEY="your_api_key_here"
    ```

2.  **Fire it up**:
    ```bash
    go run main.go # and a chat will be started! (boom)
    ```

## Tech Stack
*   Go
*   Google ADK
*   Gemini 2.0 Flash

### Help me improve 

Dude, I'm invite all of you guys to leave your feedback here and help me improve this playground. "Juan, it's unnecessary" or "Juan, your code is clean"... I don't care, let's have fun, exchange some ideas and learn together!

Happy coding!
